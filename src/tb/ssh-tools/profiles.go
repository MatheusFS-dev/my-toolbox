package ssh

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

const SSHIncludeBlock = "# BEGIN ssh-tools\nInclude ~/.ssh/ssh-tools/config.d/*.conf\n# END ssh-tools\n"

// errExternalKeyPath marks a profile whose IdentityFile lies outside the managed keys directory.
var errExternalKeyPath = errors.New("unexpected key path")

var sshAliasPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$`)

// SSHProfile describes a toolbox-managed OpenSSH connection.
type SSHProfile struct {
	Alias        string
	Hostname     string
	User         string
	Port         int
	IdentityPath string
	Health       string
}

func ValidSSHAlias(alias string) bool { return sshAliasPattern.MatchString(alias) }

func HasSSHHostCollision(config, alias string) bool {
	for _, line := range strings.Split(config, "\n") {
		fields := strings.Fields(line)
		if len(fields) > 1 && strings.EqualFold(fields[0], "Host") {
			for _, host := range fields[1:] {
				if strings.EqualFold(host, alias) {
					return true
				}
			}
		}
	}
	return false
}

func SecureSSHPath(path string, directory bool) error {
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("refusing symlink %s", path)
	}
	if directory && !info.IsDir() {
		return fmt.Errorf("%s is not a directory", path)
	}
	if !directory && !info.Mode().IsRegular() {
		return fmt.Errorf("%s is not a regular file", path)
	}
	if info.Mode().Perm()&0022 != 0 {
		return fmt.Errorf("%s is writable by group or others", path)
	}
	return nil
}

func SecureSSHPrivateKey(path string) error {
	if err := SecureSSHPath(path, false); err != nil {
		return err
	}
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if info.Mode().Perm()&0077 != 0 {
		return fmt.Errorf("private key %s is accessible by group or others", path)
	}
	return nil
}

func SSHPaths(home string) (string, string, string, string) {
	ssh := filepath.Join(home, ".ssh")
	base := filepath.Join(ssh, "ssh-tools")
	return ssh, base, filepath.Join(base, "config.d"), filepath.Join(base, "keys")
}

func EnsureSSHDirectories(home string) error {
	ssh, base, configs, keys := SSHPaths(home)
	for _, path := range []string{ssh, base, configs, keys} {
		if err := SecureSSHPath(path, true); err != nil {
			return err
		}
		if err := os.Mkdir(path, 0700); err != nil && !os.IsExist(err) {
			return err
		}
		if err := os.Chmod(path, 0700); err != nil {
			return err
		}
	}
	return nil
}

func AtomicSSHWrite(path string, data []byte, backup bool) error {
	if err := SecureSSHPath(path, false); err != nil {
		return err
	}
	if backup {
		if current, err := os.ReadFile(path); err == nil {
			name := path + ".bak-" + time.Now().Format("20060102-150405.000000000")
			file, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
			if err != nil {
				return err
			}
			if _, err := file.Write(current); err != nil {
				file.Close()
				return err
			}
			if err := file.Close(); err != nil {
				return err
			}
		} else if !os.IsNotExist(err) {
			return err
		}
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".ssh-tools-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if err := file.Chmod(0600); err != nil {
		file.Close()
		return err
	}
	if _, err := file.Write(data); err != nil {
		file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}

func ValidateSSHProfile(profile SSHProfile) error {
	if !ValidSSHAlias(profile.Alias) {
		return fmt.Errorf("invalid SSH alias %q", profile.Alias)
	}
	for _, value := range []string{profile.Hostname, profile.User} {
		if value == "" || strings.ContainsAny(value, " \t\r\n#\\\"'") || strings.HasPrefix(value, "-") {
			return fmt.Errorf("invalid hostname or user")
		}
	}
	if profile.Port < 1 || profile.Port > 65535 {
		return fmt.Errorf("SSH port must be 1 through 65535")
	}
	return nil
}

func SaveSSHProfile(home string, profile SSHProfile) error {
	if err := ValidateSSHProfile(profile); err != nil {
		return err
	}
	if err := CheckSSHProfileDestination(home, profile); err != nil {
		return err
	}
	if err := EnsureSSHDirectories(home); err != nil {
		return err
	}
	ssh, _, configs, keys := SSHPaths(home)
	rootConfig := filepath.Join(ssh, "config")
	if err := SecureSSHPath(rootConfig, false); err != nil {
		return err
	}
	config, err := os.ReadFile(rootConfig)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	text := string(config)
	if strings.Contains(text, "# BEGIN ssh-tools") && !strings.HasPrefix(text, SSHIncludeBlock) {
		return fmt.Errorf("damaged ssh-tools include block")
	}
	if !strings.HasPrefix(text, SSHIncludeBlock) {
		if HasSSHHostCollision(text, profile.Alias) {
			return fmt.Errorf("unmanaged Host %q already exists", profile.Alias)
		}
		text = SSHIncludeBlock + text
	} else if HasSSHHostCollision(strings.TrimPrefix(text, SSHIncludeBlock), profile.Alias) {
		return fmt.Errorf("unmanaged Host %q already exists", profile.Alias)
	}
	key := filepath.Join(keys, profile.Alias)
	if err := SecureSSHPrivateKey(key); err != nil {
		return err
	}
	profilePath := filepath.Join(configs, profile.Alias+".conf")
	if err := SecureSSHPath(profilePath, false); err != nil {
		return err
	}
	existingProfile, err := os.ReadFile(profilePath)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if err := AtomicSSHWrite(rootConfig, []byte(text), true); err != nil {
		return err
	}
	body := renderManagedSSHProfile(string(existingProfile), profile, key)
	return AtomicSSHWrite(profilePath, []byte(body), true)
}

func CheckSSHProfileDestination(home string, profile SSHProfile) error {
	ssh, base, configs, keys := SSHPaths(home)
	for _, path := range []string{ssh, base, configs, keys} {
		if err := SecureSSHPath(path, true); err != nil {
			return err
		}
	}
	rootConfig := filepath.Join(ssh, "config")
	if err := SecureSSHPath(rootConfig, false); err != nil {
		return err
	}
	data, err := os.ReadFile(rootConfig)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	config := string(data)
	if strings.Contains(config, "# BEGIN ssh-tools") && !strings.HasPrefix(config, SSHIncludeBlock) {
		return fmt.Errorf("damaged ssh-tools include block")
	}
	if HasSSHHostCollision(strings.TrimPrefix(config, SSHIncludeBlock), profile.Alias) {
		return fmt.Errorf("unmanaged Host %q already exists", profile.Alias)
	}
	if err := SecureSSHPrivateKey(filepath.Join(keys, profile.Alias)); err != nil {
		return err
	}
	if err := SecureSSHPath(filepath.Join(keys, profile.Alias+".pub"), false); err != nil {
		return err
	}
	return SecureSSHPath(filepath.Join(configs, profile.Alias+".conf"), false)
}

func LoadSSHProfiles(home string) ([]SSHProfile, error) {
	ssh, base, configs, keys := SSHPaths(home)
	for _, path := range []string{ssh, base, configs, keys} {
		if err := SecureSSHPath(path, true); err != nil {
			return nil, err
		}
	}
	if err := SecureSSHPath(filepath.Join(ssh, "config"), false); err != nil {
		return nil, err
	}
	if err := SecureSSHPath(configs, true); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(configs)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	profiles := []SSHProfile{}
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".conf") {
			continue
		}
		alias := strings.TrimSuffix(entry.Name(), ".conf")
		if !ValidSSHAlias(alias) {
			return nil, fmt.Errorf("invalid profile filename %q", entry.Name())
		}
		path := filepath.Join(configs, entry.Name())
		if err := SecureSSHPath(path, false); err != nil {
			return nil, err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		profile, err := ParseManagedSSHProfile(alias, string(data), filepath.Join(keys, alias))
		if errors.Is(err, errExternalKeyPath) {
			// The profile uses a key this tool does not manage. Leave it untouched.
			continue
		}
		if err != nil {
			return nil, err
		}
		if err := ValidateSSHProfile(profile); err != nil {
			return nil, err
		}
		if profile.IdentityPath != filepath.Join(keys, alias) {
			return nil, fmt.Errorf("unexpected key path in profile %q", alias)
		}
		if err := SecureSSHPrivateKey(profile.IdentityPath); err != nil {
			return nil, err
		}
		if _, err := os.Stat(profile.IdentityPath); os.IsNotExist(err) {
			profile.Health = "missing key"
		} else if err != nil {
			return nil, err
		} else {
			publicKey := profile.IdentityPath + ".pub"
			if err := SecureSSHPath(publicKey, false); err != nil {
				return nil, err
			}
			if _, err := os.Stat(publicKey); os.IsNotExist(err) {
				profile.Health = "missing public key"
			} else if err != nil {
				return nil, err
			} else {
				command := exec.Command("ssh-keygen", "-y", "-P", "", "-f", profile.IdentityPath)
				command.Stdout, command.Stderr = io.Discard, io.Discard
				if command.Run() != nil {
					profile.Health = "damaged key"
				} else {
					profile.Health = "saved"
				}
			}
		}
		profiles = append(profiles, profile)
	}
	sort.Slice(profiles, func(i, j int) bool { return profiles[i].Alias < profiles[j].Alias })
	return profiles, nil
}

func parseSSHDirective(line string) (string, string, bool) {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" || strings.HasPrefix(trimmed, "#") {
		return "", "", false
	}
	separator := strings.IndexAny(trimmed, " \t=")
	if separator < 0 {
		return trimmed, "", true
	}
	key := trimmed[:separator]
	value := strings.TrimSpace(trimmed[separator:])
	if strings.HasPrefix(value, "=") {
		value = strings.TrimSpace(value[1:])
	}
	return key, value, true
}

func hostBlockMatchesAlias(value, alias string) bool {
	for _, host := range strings.Fields(value) {
		if host == alias {
			return true
		}
	}
	return false
}

func renderManagedSSHProfile(existing string, profile SSHProfile, key string) string {
	canonical := fmt.Sprintf("Host %s\n    HostName %s\n    User %s\n    Port %d\n    IdentityFile %s\n    IdentitiesOnly yes\n", profile.Alias, profile.Hostname, profile.User, profile.Port, strconv.Quote(key))
	if strings.TrimSpace(existing) == "" {
		return canonical
	}
	lines := strings.Split(strings.TrimSuffix(existing, "\n"), "\n")
	updated := map[string]bool{}
	appendMissing := func(out []string) []string {
		if !updated["hostname"] {
			out = append(out, fmt.Sprintf("    HostName %s", profile.Hostname))
		}
		if !updated["user"] {
			out = append(out, fmt.Sprintf("    User %s", profile.User))
		}
		if !updated["port"] {
			out = append(out, fmt.Sprintf("    Port %d", profile.Port))
		}
		if !updated["identityfile"] {
			out = append(out, fmt.Sprintf("    IdentityFile %s", strconv.Quote(key)))
		}
		if !updated["identitiesonly"] {
			out = append(out, "    IdentitiesOnly yes")
		}
		return out
	}

	var out []string
	inTargetBlock := false
	foundTargetBlock := false
	for _, line := range lines {
		directive, value, ok := parseSSHDirective(line)
		if !ok {
			out = append(out, line)
			continue
		}
		lower := strings.ToLower(directive)
		if lower == "host" || lower == "match" {
			if inTargetBlock {
				out = appendMissing(out)
				inTargetBlock = false
			}
			if lower == "host" && !foundTargetBlock && hostBlockMatchesAlias(value, profile.Alias) {
				inTargetBlock = true
				foundTargetBlock = true
			}
			out = append(out, line)
			continue
		}
		if !inTargetBlock {
			out = append(out, line)
			continue
		}
		switch lower {
		case "hostname":
			out = append(out, fmt.Sprintf("    HostName %s", profile.Hostname))
			updated["hostname"] = true
		case "user":
			out = append(out, fmt.Sprintf("    User %s", profile.User))
			updated["user"] = true
		case "port":
			out = append(out, fmt.Sprintf("    Port %d", profile.Port))
			updated["port"] = true
		case "identityfile":
			if !updated["identityfile"] {
				out = append(out, fmt.Sprintf("    IdentityFile %s", strconv.Quote(key)))
				updated["identityfile"] = true
			} else {
				out = append(out, line)
			}
		case "identitiesonly":
			out = append(out, "    IdentitiesOnly yes")
			updated["identitiesonly"] = true
		default:
			out = append(out, line)
		}
	}
	if inTargetBlock {
		out = appendMissing(out)
	}
	if !foundTargetBlock {
		return canonical
	}
	return strings.Join(out, "\n") + "\n"
}

func ParseManagedSSHProfile(alias, content, expectedKey string) (SSHProfile, error) {
	profile := SSHProfile{Alias: alias, Port: 22}
	seen := map[string]bool{}
	inTargetBlock := false
	foundTargetBlock := false
	for _, line := range strings.Split(content, "\n") {
		directive, value, ok := parseSSHDirective(line)
		if !ok {
			continue
		}
		key := strings.ToLower(directive)
		if key == "host" || key == "match" {
			if key == "host" && hostBlockMatchesAlias(value, alias) {
				if foundTargetBlock {
					return SSHProfile{}, fmt.Errorf("duplicate host in profile %q", alias)
				}
				foundTargetBlock = true
				inTargetBlock = true
			} else {
				inTargetBlock = false
			}
			continue
		}
		if !inTargetBlock {
			continue
		}
		switch key {
		case "hostname":
			if seen[key] {
				return SSHProfile{}, fmt.Errorf("duplicate %s in profile %q", key, alias)
			}
			seen[key] = true
			profile.Hostname = value
		case "user":
			if seen[key] {
				return SSHProfile{}, fmt.Errorf("duplicate %s in profile %q", key, alias)
			}
			seen[key] = true
			profile.User = value
		case "port":
			if seen[key] {
				return SSHProfile{}, fmt.Errorf("duplicate %s in profile %q", key, alias)
			}
			seen[key] = true
			parsed, err := strconv.Atoi(value)
			if err != nil {
				return SSHProfile{}, fmt.Errorf("invalid port in profile %q", alias)
			}
			profile.Port = parsed
		case "identityfile":
			if strings.HasPrefix(value, "\"") {
				parsed, err := strconv.Unquote(value)
				if err != nil {
					return SSHProfile{}, fmt.Errorf("invalid identity path in profile %q: %w", alias, err)
				}
				value = parsed
			}
			if !seen[key] {
				seen[key] = true
				profile.IdentityPath = value
			} else if value == expectedKey {
				profile.IdentityPath = value
			}
		}
	}
	if !foundTargetBlock {
		return SSHProfile{}, fmt.Errorf("missing host %q in profile %q", alias, alias)
	}
	for _, key := range []string{"hostname", "user", "identityfile"} {
		if !seen[key] {
			return SSHProfile{}, fmt.Errorf("missing %s in profile %q", key, alias)
		}
	}
	if err := ValidateSSHProfile(profile); err != nil {
		return SSHProfile{}, err
	}
	if profile.IdentityPath != expectedKey {
		return SSHProfile{}, fmt.Errorf("%w in profile %q", errExternalKeyPath, alias)
	}
	return profile, nil
}

func RemoveSSHProfile(home, alias string) error {
	if !ValidSSHAlias(alias) {
		return fmt.Errorf("invalid SSH alias")
	}
	_, _, configs, keys := SSHPaths(home)
	for _, path := range []string{filepath.Join(configs, alias+".conf"), filepath.Join(keys, alias), filepath.Join(keys, alias+".pub")} {
		if err := SecureSSHPath(path, false); err != nil {
			return err
		}
	}
	for _, path := range []string{filepath.Join(configs, alias+".conf"), filepath.Join(keys, alias), filepath.Join(keys, alias+".pub")} {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}
