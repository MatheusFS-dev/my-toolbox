param(
    [Parameter(DontShow = $true)]
    [scriptblock]$UserPathReader = { [Environment]::GetEnvironmentVariable('Path', 'User') },
    [Parameter(DontShow = $true)]
    [scriptblock]$UserPathWriter = { param([string]$Value) [Environment]::SetEnvironmentVariable('Path', $Value, 'User') },
    [Parameter(DontShow = $true)]
    [scriptblock]$DocumentsPathReader = { [Environment]::GetFolderPath([Environment+SpecialFolder]::MyDocuments) },
    [Parameter(DontShow = $true)]
    [scriptblock]$CommandReader = { param([string]$Name) Get-Command $Name -ErrorAction SilentlyContinue },
    [Parameter(DontShow = $true)]
    [scriptblock]$ReaderValidator = {
        param([string]$ReaderPath, [string[]]$ReaderArguments)

        $Process = [Diagnostics.Process]::new()
        try {
            $Process.StartInfo.FileName = $ReaderPath
            $Process.StartInfo.Arguments = $ReaderArguments -join ' '
            $Process.StartInfo.UseShellExecute = $false
            $Process.StartInfo.CreateNoWindow = $true
            if (-not $Process.Start()) {
                throw 'Bundled Markdown reader could not start.'
            }
            $Process.WaitForExit()
            return $Process.ExitCode
        } finally {
            $Process.Dispose()
        }
    }
)

$ErrorActionPreference = 'Stop'

$Repository = 'MatheusFS-dev/my-toolbox'
$UpdateMode = $env:TOOLBOX_UPDATE -eq '1'
$ExpectedVersion = [string]$env:TOOLBOX_EXPECTED_VERSION
$LocalAppData = [string]$env:LOCALAPPDATA
$DataRoot = if ([string]::IsNullOrWhiteSpace($LocalAppData)) { '' } else { Join-Path $LocalAppData 'my-toolbox' }
$VersionsRoot = if ($DataRoot.Length -eq 0) { '' } else { Join-Path $DataRoot 'versions' }
$CurrentFile = if ($DataRoot.Length -eq 0) { '' } else { Join-Path $DataRoot 'current.txt' }
$WrapperRoot = if ($DataRoot.Length -eq 0) { '' } else { Join-Path $DataRoot 'bin' }
$WrapperPath = if ($WrapperRoot.Length -eq 0) { '' } else { Join-Path $WrapperRoot 'tb.cmd' }
$CompletionRoot = if ($DataRoot.Length -eq 0) { '' } else { Join-Path $DataRoot 'completions' }
$TemporaryRoot = $null
$TemporaryCurrent = $null
$TemporaryWrapper = $null
$StagingPayload = $null
$TransactionLock = $null
$CurrentStage = 0
$CurrentStageName = ''
$PublishedVersion = $false
$PublishedWrapper = $false
$Activated = $false
$SavedCurrent = $null
$SavedWrapper = $null
$CompletionPublished = $false
$CompletionReplaced = $false
$SavedCompletionRoot = $null
$PublishedProfiles = @()
$InstallSucceeded = $false
$OutputStarted = $false

function Write-Status {
    <#
    .SYNOPSIS
    Writes one installer status line with optional interactive-terminal color.
    .PARAMETER Kind
    INFO, SUCCESS, or ERROR. The value selects the label and interactive color.
    .PARAMETER Message
    Plain ASCII status text. Redirected output always remains uncolored.
    .OUTPUTS
    System.String when output is redirected; otherwise writes directly to the host.
    #>
    param(
        [Parameter(Mandatory = $true)]
        [ValidateSet('INFO', 'SUCCESS', 'ERROR')]
        [string]$Kind,
        [Parameter(Mandatory = $true)]
        [string]$Message
    )

    if (-not $script:OutputStarted) {
        [Console]::Out.WriteLine('')
        $script:OutputStarted = $true
    }
    $Text = '[{0} install {1}] {2}' -f [DateTime]::Now.ToString('HH:mm:ss'), $Kind, $Message
    if ([Console]::IsOutputRedirected) {
        Write-Output $Text
        return
    }
    if ($Kind -eq 'INFO') {
        Write-Host $Text
        return
    }
    $Color = switch ($Kind) {
        'SUCCESS' { 'Green' }
        'ERROR' { 'Red' }
    }
    Write-Host $Text -ForegroundColor $Color
}

function Show-PathGuide {
    Write-Output ('')
    Write-Output ('If tb is not recognized, add it to PATH:')
    Write-Output ('')
    Write-Output ('  Current PowerShell session')
    Write-Output ('  $env:Path = "$env:LOCALAPPDATA\my-toolbox\bin;$env:Path"')
    Write-Output ('')
    Write-Output ('  Persist for future PowerShell sessions')
    Write-Output ('  New-Item -ItemType Directory -Force (Split-Path $PROFILE) | Out-Null')
    Write-Output ('  Add-Content -Path $PROFILE -Value ''$env:Path = "$env:LOCALAPPDATA\my-toolbox\bin;$env:Path"''')
    Write-Output ('')
}

function Start-Stage {
    <#
    .SYNOPSIS
    Marks and reports the active installer stage.
    .PARAMETER Number
    One-based stage number in the fixed seven-stage bootstrap sequence.
    .PARAMETER Name
    Stable stage label used by INFO, OK, and FAIL messages.
    .OUTPUTS
    None.
    #>
    param(
        [Parameter(Mandatory = $true)]
        [int]$Number,
        [Parameter(Mandatory = $true)]
        [string]$Name
    )

    $script:CurrentStage = $Number
    $script:CurrentStageName = $Name
    Write-Status -Kind INFO -Message "Stage $CurrentStage/7: $CurrentStageName"
}

function Complete-Stage {
    <#
    .SYNOPSIS
    Reports successful completion of the current installer stage.
    .OUTPUTS
    None.
    #>
    Write-Status -Kind INFO -Message "Completed stage $CurrentStage/7: $CurrentStageName"
}

function Get-PrerequisiteCommandPath {
    <#
    .SYNOPSIS
    Resolves one command through the installer's injectable command reader.
    .PARAMETER Name
    Command or launcher name to resolve.
    .OUTPUTS
    System.String when the command exists; otherwise no output.
    #>
    param(
        [Parameter(Mandatory = $true)]
        [string]$Name
    )

    $Resolved = & $CommandReader $Name
    if ($null -eq $Resolved) {
        return $null
    }
    if ($Resolved -is [string]) {
        return [string]$Resolved
    }
    foreach ($Property in @('Source', 'Path', 'Definition', 'Name')) {
        $Value = $Resolved.$Property
        if (-not [string]::IsNullOrWhiteSpace([string]$Value)) {
            return [string]$Value
        }
    }
    return $null
}

function Test-PrerequisitePathWritable {
    <#
    .SYNOPSIS
    Verifies that a path or its nearest existing ancestor accepts a temporary file.
    .PARAMETER Path
    Absolute installation or profile directory to validate without creating toolbox files.
    .OUTPUTS
    System.Boolean.
    #>
    param(
        [Parameter(Mandatory = $true)]
        [string]$Path
    )

    try {
        $Candidate = [IO.Path]::GetFullPath($Path)
        while (-not [IO.Directory]::Exists($Candidate)) {
            if ([IO.File]::Exists($Candidate)) {
                return $false
            }
            $Parent = [IO.Directory]::GetParent($Candidate)
            if ($null -eq $Parent) {
                return $false
            }
            $Candidate = $Parent.FullName
        }
        $Probe = Join-Path $Candidate ('.my-toolbox-write-' + [Guid]::NewGuid())
        $Stream = [IO.File]::Open($Probe, [IO.FileMode]::CreateNew, [IO.FileAccess]::Write, [IO.FileShare]::None)
        $Stream.Dispose()
        [IO.File]::Delete($Probe)
        return $true
    } catch {
        if ($null -ne $Probe -and [IO.File]::Exists($Probe)) {
            [IO.File]::Delete($Probe)
        }
        return $false
    }
}

function Get-ManagedFilePrerequisiteFailure {
    <#
    .SYNOPSIS
    Validates one managed file target without changing its contents.
    .PARAMETER Path
    Managed file path to inspect.
    .PARAMETER Label
    User-facing target name used in actionable failures.
    .PARAMETER RejectReparsePoint
    Rejects symbolic links and other reparse points when true.
    .PARAMETER RequireWritable
    Rejects a read-only existing regular file when true.
    .OUTPUTS
    System.String when the target is invalid; otherwise no output.
    #>
    param(
        [Parameter(Mandatory = $true)]
        [string]$Path,
        [Parameter(Mandatory = $true)]
        [string]$Label,
        [bool]$RejectReparsePoint = $true,
        [bool]$RequireWritable = $false
    )

    if ([IO.Directory]::Exists($Path)) {
        return "$Label has unsupported type: $Path"
    }
    if (-not [IO.File]::Exists($Path)) {
        return $null
    }
    try {
        $Attributes = [IO.File]::GetAttributes($Path)
        if ($RejectReparsePoint -and ($Attributes -band [IO.FileAttributes]::ReparsePoint)) {
            return "$Label has unsupported type: $Path"
        }
        if ($RequireWritable -and ($Attributes -band [IO.FileAttributes]::ReadOnly)) {
            return "$Label is not writable: $Path"
        }
        $RequiredAccess = if ($RequireWritable) { [IO.FileAccess]::ReadWrite } else { [IO.FileAccess]::Read }
        $Stream = [IO.File]::Open($Path, [IO.FileMode]::Open, $RequiredAccess, [IO.FileShare]::ReadWrite)
        $Stream.Dispose()
    } catch {
        return "$Label is not readable: $Path"
    }
    return $null
}

function Get-PrerequisiteFailures {
    <#
    .SYNOPSIS
    Inventories all Windows bootstrap capabilities and environment paths.
    .OUTPUTS
    System.String for each actionable prerequisite failure.
    #>
    $Failures = @()
    $MissingCapabilities = @()
    foreach ($CommandName in @('Invoke-RestMethod', 'Invoke-WebRequest', 'Get-FileHash')) {
        if ([string]::IsNullOrWhiteSpace((Get-PrerequisiteCommandPath -Name $CommandName))) {
            $MissingCapabilities += $CommandName
        }
    }
    if ($MissingCapabilities.Count -gt 0) {
        $Failures += 'Missing PowerShell capabilities: ' + ($MissingCapabilities -join ', ') + '.'
        $Failures += 'Install Windows PowerShell 5.1 or PowerShell 7 to provide the missing capabilities.'
    }
    if ($PSVersionTable.PSVersion -lt [Version]'5.1') {
        $Failures += 'my-toolbox requires Windows PowerShell 5.1 or PowerShell 7.'
    }
    $OperatingSystemArchitecture = if ($env:PROCESSOR_ARCHITEW6432) { $env:PROCESSOR_ARCHITEW6432 } else { $env:PROCESSOR_ARCHITECTURE }
    if (-not [Environment]::Is64BitOperatingSystem -or ($OperatingSystemArchitecture -and $OperatingSystemArchitecture -ne 'AMD64')) {
        $Failures += 'my-toolbox requires 64-bit Windows on x64.'
    }

    if ([string]::IsNullOrWhiteSpace($LocalAppData) -or -not [IO.Path]::IsPathRooted($LocalAppData)) {
        $Failures += 'LOCALAPPDATA is not set to an absolute path.'
    }
    $Documents = [string](& $DocumentsPathReader)
    if ([string]::IsNullOrWhiteSpace($Documents)) {
        $Failures += 'The current user Documents known folder could not be resolved.'
    } elseif (-not [IO.Path]::IsPathRooted($Documents)) {
        $Failures += "The current user Documents path is not absolute: $Documents"
    }

    $TemporaryBase = [IO.Path]::GetTempPath()
    try {
        if (-not [IO.Directory]::Exists($TemporaryBase)) {
            throw "Temporary directory does not exist: $TemporaryBase"
        }
        $TemporaryProbe = Join-Path $TemporaryBase ('my-toolbox-prerequisite-' + [Guid]::NewGuid())
        [IO.Directory]::CreateDirectory($TemporaryProbe) | Out-Null
        [IO.Directory]::Delete($TemporaryProbe)
    } catch {
        if ($null -ne $TemporaryProbe -and [IO.Directory]::Exists($TemporaryProbe)) {
            [IO.Directory]::Delete($TemporaryProbe, $true)
        }
        $Failures += "Cannot create a temporary directory under $TemporaryBase."
    }

    if (-not [string]::IsNullOrWhiteSpace($LocalAppData) -and [IO.Path]::IsPathRooted($LocalAppData)) {
        foreach ($PathState in @(
            [pscustomobject]@{ Path = $DataRoot; Label = 'Toolbox data path' },
            [pscustomobject]@{ Path = $VersionsRoot; Label = 'Toolbox versions path' },
            [pscustomobject]@{ Path = $CompletionRoot; Label = 'Toolbox completion path' },
            [pscustomobject]@{ Path = $WrapperRoot; Label = 'Toolbox wrapper path' }
        )) {
            if (-not (Test-PrerequisitePathWritable -Path $PathState.Path)) {
                $Failures += "$($PathState.Label) is not writable: $($PathState.Path)"
            }
        }
    }
    if (-not [string]::IsNullOrWhiteSpace($Documents) -and [IO.Path]::IsPathRooted($Documents)) {
        foreach ($ProfileRoot in @($Documents, (Join-Path $Documents 'WindowsPowerShell'), (Join-Path $Documents 'PowerShell'))) {
            if (-not (Test-PrerequisitePathWritable -Path $ProfileRoot)) {
                $Failures += "PowerShell profile path is not writable: $ProfileRoot"
            }
        }
    }
    if (-not [string]::IsNullOrWhiteSpace($LocalAppData) -and [IO.Path]::IsPathRooted($LocalAppData)) {
        $ManagedFileFailure = Get-ManagedFilePrerequisiteFailure -Path $CurrentFile -Label 'Toolbox current file'
        if ($null -ne $ManagedFileFailure) {
            $Failures += $ManagedFileFailure
        }
        $ManagedFileFailure = Get-ManagedFilePrerequisiteFailure -Path $WrapperPath -Label 'Toolbox wrapper' -RejectReparsePoint $false
        if ($null -ne $ManagedFileFailure) {
            $Failures += $ManagedFileFailure
        }
    }
    if (-not [string]::IsNullOrWhiteSpace($Documents) -and [IO.Path]::IsPathRooted($Documents)) {
        foreach ($ProfilePath in @((Join-Path $Documents 'WindowsPowerShell\profile.ps1'), (Join-Path $Documents 'PowerShell\profile.ps1'))) {
            $ManagedFileFailure = Get-ManagedFilePrerequisiteFailure -Path $ProfilePath -Label 'PowerShell profile' -RequireWritable $true
            if ($null -ne $ManagedFileFailure) {
                $Failures += $ManagedFileFailure
            }
        }
    }
    return $Failures
}

function Get-NormalizedPathEntry {
    <#
    .SYNOPSIS
    Normalizes a PATH entry for identity comparison only.
    .PARAMETER Entry
    A single PATH entry that may be quoted or end in a directory separator.
    .OUTPUTS
    System.String.
    #>
    param(
        [AllowEmptyString()]
        [string]$Entry
    )

    $Normalized = $Entry.Trim()
    if ($Normalized.Length -ge 2 -and $Normalized[0] -eq '"' -and $Normalized[$Normalized.Length - 1] -eq '"') {
        $Normalized = $Normalized.Substring(1, $Normalized.Length - 2)
    }
    return $Normalized.TrimEnd([IO.Path]::DirectorySeparatorChar, [IO.Path]::AltDirectorySeparatorChar)
}

function Add-PathEntry {
    <#
    .SYNOPSIS
    Appends one PATH entry unless an equivalent entry is already present.
    .PARAMETER Value
    Existing PATH text to preserve byte-for-byte as the result prefix.
    .PARAMETER Entry
    Directory to append when absent.
    .OUTPUTS
    System.String.
    #>
    param(
        [AllowNull()]
        [AllowEmptyString()]
        [string]$Value,
        [Parameter(Mandatory = $true)]
        [string]$Entry
    )

    $Existing = if ($null -eq $Value) { '' } else { $Value }
    $NormalizedEntry = Get-NormalizedPathEntry -Entry $Entry
    foreach ($Candidate in ($Existing -split ';')) {
        if ([string]::Equals((Get-NormalizedPathEntry -Entry $Candidate), $NormalizedEntry, [StringComparison]::OrdinalIgnoreCase)) {
            return $Existing
        }
    }
    if ([string]::IsNullOrEmpty($Existing) -or $Existing.EndsWith(';')) {
        return $Existing + $Entry
    }
    return $Existing + ';' + $Entry
}

function Enable-ToolboxPath {
    <#
    .SYNOPSIS
    Activates the toolbox wrapper for future and current processes.
    .OUTPUTS
    None.
    #>
    $UserPath = & $UserPathReader
    $UpdatedUserPath = Add-PathEntry -Value $UserPath -Entry $WrapperRoot
    if ($UpdatedUserPath -cne $UserPath) {
        & $UserPathWriter $UpdatedUserPath | Out-Null
    }
    $env:PATH = Add-PathEntry -Value $env:PATH -Entry $WrapperRoot
}

function New-CompletionProfileState {
    <#
    .SYNOPSIS
    Builds and validates one exact PowerShell profile activation candidate.
    .PARAMETER Path
    CurrentUserAllHosts profile path whose unrelated bytes must remain unchanged.
    .PARAMETER SourceLine
    Exact ASCII command that loads the stable toolbox completion registration.
    .OUTPUTS
    PSCustomObject containing original bytes, candidate bytes, and path state for publication and rollback.
    #>
    param(
        [Parameter(Mandatory = $true)]
        [string]$Path,
        [Parameter(Mandatory = $true)]
        [string]$SourceLine
    )

    $StartMarker = '# >>> my-toolbox completion >>>'
    $EndMarker = '# <<< my-toolbox completion <<<'
    $Existed = Test-Path -LiteralPath $Path -PathType Leaf
    if (-not $Existed -and (Test-Path -LiteralPath $Path)) {
        throw "PowerShell profile is not a regular file: $Path"
    }
    if ($Existed) {
        $OriginalBytes = [IO.File]::ReadAllBytes($Path)
    } else {
        $OriginalBytes = [byte[]]::new(0)
    }
    $Encoding = [Text.Encoding]::Default
    $PreambleLength = 0
    $AddUtf8Preamble = $false
    $Text = $null
    if ($OriginalBytes.Length -ge 3 -and $OriginalBytes[0] -eq 0xEF -and $OriginalBytes[1] -eq 0xBB -and $OriginalBytes[2] -eq 0xBF) {
        $Encoding = [Text.UTF8Encoding]::new($true, $true)
        $PreambleLength = 3
    } elseif ($OriginalBytes.Length -ge 2 -and $OriginalBytes[0] -eq 0xFF -and $OriginalBytes[1] -eq 0xFE) {
        $Encoding = [Text.UnicodeEncoding]::new($false, $true, $true)
        $PreambleLength = 2
    } elseif ($OriginalBytes.Length -ge 2 -and $OriginalBytes[0] -eq 0xFE -and $OriginalBytes[1] -eq 0xFF) {
        $Encoding = [Text.UnicodeEncoding]::new($true, $true, $true)
        $PreambleLength = 2
    } else {
        # PowerShell 7 writes BOM-less UTF-8 by default. Decode it strictly
        # before using the Windows PowerShell system-code-page fallback.
        $Utf8Encoding = [Text.UTF8Encoding]::new($false, $true)
        try {
            $Text = $Utf8Encoding.GetString($OriginalBytes)
            $Encoding = $Utf8Encoding
            # Windows PowerShell 5.1 requires the UTF-8 preamble to decode
            # non-ASCII script files as UTF-8 when it loads the profile.
            $AddUtf8Preamble = $true
        } catch [Text.DecoderFallbackException] {
            $Text = $Encoding.GetString($OriginalBytes)
        }
    }
    if ($null -eq $Text) {
        $Text = $Encoding.GetString($OriginalBytes, $PreambleLength, $OriginalBytes.Length - $PreambleLength)
    }
    $StartOccurrences = [regex]::Matches($Text, [regex]::Escape($StartMarker)).Count
    $EndOccurrences = [regex]::Matches($Text, [regex]::Escape($EndMarker)).Count
    $StartLines = [regex]::Matches($Text, '(?m)^' + [regex]::Escape($StartMarker) + '\r?$').Count
    $EndLines = [regex]::Matches($Text, '(?m)^' + [regex]::Escape($EndMarker) + '\r?$').Count
    if ($StartOccurrences -ne $StartLines -or $EndOccurrences -ne $EndLines -or $StartLines -ne $EndLines -or $StartLines -gt 1) {
        throw "Malformed my-toolbox completion markers in $Path."
    }

    $BlockWithoutTerminator = "$StartMarker`r`n$SourceLine`r`n$EndMarker"
    if ($StartLines -eq 1) {
        $StartIndex = $Text.IndexOf($StartMarker, [StringComparison]::Ordinal)
        $EndIndex = $Text.IndexOf($EndMarker, $StartIndex, [StringComparison]::Ordinal)
        $ManagedBlock = $Text.Substring($StartIndex, $EndIndex + $EndMarker.Length - $StartIndex)
        if ($ManagedBlock -cne $BlockWithoutTerminator) {
            throw "Malformed my-toolbox completion block in $Path."
        }
        $CandidateBytes = $OriginalBytes
    } else {
        $Separator = if ($OriginalBytes.Length -eq 0) { '' } else { "`r`n" }
        $AddedBytes = $Encoding.GetBytes("$Separator$BlockWithoutTerminator`r`n")
        $CandidateBytes = [byte[]]::new($OriginalBytes.Length + $AddedBytes.Length)
        [Array]::Copy($OriginalBytes, 0, $CandidateBytes, 0, $OriginalBytes.Length)
        [Array]::Copy($AddedBytes, 0, $CandidateBytes, $OriginalBytes.Length, $AddedBytes.Length)
    }
    $CandidatePreambleLength = $PreambleLength
    if ($AddUtf8Preamble) {
        # Prefixing the preamble leaves every unrelated original byte intact
        # while making the resulting profile portable across both runtimes.
        $Utf8Preamble = [byte[]](0xEF, 0xBB, 0xBF)
        $BytesWithPreamble = [byte[]]::new($Utf8Preamble.Length + $CandidateBytes.Length)
        [Array]::Copy($Utf8Preamble, 0, $BytesWithPreamble, 0, $Utf8Preamble.Length)
        [Array]::Copy($CandidateBytes, 0, $BytesWithPreamble, $Utf8Preamble.Length, $CandidateBytes.Length)
        $CandidateBytes = $BytesWithPreamble
        $CandidatePreambleLength = $Utf8Preamble.Length
    }

    $Tokens = $null
    $ParseErrors = $null
    $CandidateText = $Encoding.GetString($CandidateBytes, $CandidatePreambleLength, $CandidateBytes.Length - $CandidatePreambleLength)
    [void][Management.Automation.Language.Parser]::ParseInput($CandidateText, [ref]$Tokens, [ref]$ParseErrors)
    if ($ParseErrors.Count -gt 0) {
        throw "PowerShell profile candidate is invalid for ${Path}: $ParseErrors"
    }
    return [pscustomobject]@{
        Path = $Path
        Parent = Split-Path -Parent $Path
        ParentExisted = Test-Path -LiteralPath (Split-Path -Parent $Path) -PathType Container
        Existed = $Existed
        OriginalBytes = $OriginalBytes
        CandidateBytes = $CandidateBytes
    }
}

function Enable-ToolboxCompletion {
    <#
    .SYNOPSIS
    Publishes stable completion assets and exact PowerShell profile blocks.
    .DESCRIPTION
    Validates both profile candidates before publication. Existing managed
    assets and profile bytes are left unchanged when already current, while
    missing or stale managed assets are replaced transactionally.
    .OUTPUTS
    None.
    #>
    foreach ($CompletionAsset in @('_tb', 'tb.bash', 'tb.ps1')) {
        if (-not (Test-Path -LiteralPath (Join-Path $VersionRoot "completions\$CompletionAsset") -PathType Leaf)) {
            throw "Installed version is missing completion asset $CompletionAsset."
        }
    }

    $Documents = [string](& $DocumentsPathReader)
    if ([string]::IsNullOrWhiteSpace($Documents)) {
        throw 'The current user Documents known folder could not be resolved.'
    }
    $CompletionSourceLine = ". (Join-Path `$env:LOCALAPPDATA 'my-toolbox\completions\tb.ps1')"
    $ProfileStates = @(
        New-CompletionProfileState -Path (Join-Path $Documents 'WindowsPowerShell\profile.ps1') -SourceLine $CompletionSourceLine
        New-CompletionProfileState -Path (Join-Path $Documents 'PowerShell\profile.ps1') -SourceLine $CompletionSourceLine
    )

    $CompletionAssetsMatch = Test-Path -LiteralPath $CompletionRoot -PathType Container
    if (-not $CompletionAssetsMatch -and (Test-Path -LiteralPath $CompletionRoot)) {
        throw "Completion path is not a directory: $CompletionRoot"
    }
    if ($CompletionAssetsMatch) {
        foreach ($CompletionAsset in @('_tb', 'tb.bash', 'tb.ps1')) {
            $VersionAsset = Join-Path $VersionRoot "completions\$CompletionAsset"
            $StableAsset = Join-Path $CompletionRoot $CompletionAsset
            if (-not (Test-Path -LiteralPath $StableAsset -PathType Leaf) -or -not [Collections.StructuralComparisons]::StructuralEqualityComparer.Equals([IO.File]::ReadAllBytes($VersionAsset), [IO.File]::ReadAllBytes($StableAsset))) {
                $CompletionAssetsMatch = $false
                break
            }
        }
    }
    if (-not $CompletionAssetsMatch) {
        if (Test-Path -LiteralPath $CompletionRoot -PathType Container) {
            $script:SavedCompletionRoot = Join-Path $DataRoot ('.completions-previous-' + [Guid]::NewGuid())
            Move-Item -LiteralPath $CompletionRoot -Destination $SavedCompletionRoot
            $script:CompletionReplaced = $true
        } else {
            $script:CompletionPublished = $true
        }
        Copy-Item -LiteralPath (Join-Path $VersionRoot 'completions') -Destination $CompletionRoot -Recurse
    }

    foreach ($ProfileState in $ProfileStates) {
        if ([Collections.StructuralComparisons]::StructuralEqualityComparer.Equals($ProfileState.OriginalBytes, $ProfileState.CandidateBytes)) {
            continue
        }
        New-Item -ItemType Directory -Force -Path $ProfileState.Parent | Out-Null
        $script:PublishedProfiles += $ProfileState
        [IO.File]::WriteAllBytes($ProfileState.Path, $ProfileState.CandidateBytes)
    }
}

function Get-LatestReleaseTag {
    <#
    .SYNOPSIS
    Resolves the latest release tag from the github.com redirect.

    .DESCRIPTION
    Uses the web redirect instead of the REST API, whose unauthenticated limit
    of 60 requests per hour per IP returns 403 on shared networks.
    #>
    param([Parameter(Mandatory = $true)][string]$Repository)

    $Response = Invoke-WebRequest -Uri "https://github.com/$Repository/releases/latest" -Method Head -UseBasicParsing
    $Base = $Response.BaseResponse
    # Windows PowerShell 5.1 exposes ResponseUri, PowerShell 7 exposes RequestMessage.RequestUri.
    $Final = if ($Base.PSObject.Properties['ResponseUri']) { $Base.ResponseUri } else { $Base.RequestMessage.RequestUri }
    if ($null -eq $Final -or ([Uri]$Final).AbsolutePath -notmatch '/releases/tag/([^/]+)$') {
        throw "Latest release redirect did not resolve to a tag: $Final"
    }
    return [Uri]::UnescapeDataString($Matches[1])
}

function Expand-ToolboxArchive {
    <#
    .SYNOPSIS
    Extracts a toolbox ZIP while preserving validated symbolic links.
    .PARAMETER ArchivePath
    Existing release ZIP file to read.
    .PARAMETER Destination
    New extraction root. Every archive path and symbolic-link target must stay
    within this directory.
    .OUTPUTS
    None.
    #>
    param(
        [Parameter(Mandatory = $true)]
        [string]$ArchivePath,
        [Parameter(Mandatory = $true)]
        [string]$Destination
    )

    Add-Type -AssemblyName System.IO.Compression.FileSystem
    New-Item -ItemType Directory -Path $Destination | Out-Null
    $Root = [IO.Path]::GetFullPath($Destination)
    $RootPrefix = $Root.TrimEnd([IO.Path]::DirectorySeparatorChar, [IO.Path]::AltDirectorySeparatorChar) + [IO.Path]::DirectorySeparatorChar
    $ArchiveObject = [IO.Compression.ZipFile]::OpenRead($ArchivePath)
    $SymbolicLinks = @()
    try {
        foreach ($Entry in $ArchiveObject.Entries) {
            $ArchiveName = $Entry.FullName.Replace('\', '/')
            if ([string]::IsNullOrEmpty($ArchiveName)) {
                continue
            }
            $RelativePath = $ArchiveName.Replace('/', [IO.Path]::DirectorySeparatorChar)
            $EntryPath = [IO.Path]::GetFullPath((Join-Path $Root $RelativePath))
            if (-not $EntryPath.StartsWith($RootPrefix, [StringComparison]::OrdinalIgnoreCase)) {
                throw "Archive contains unsafe path $ArchiveName."
            }
            $UnixType = (($Entry.ExternalAttributes -shr 16) -band 0xF000)
            if ($UnixType -eq 0xA000) {
                if ($EntryPath -eq (Join-Path $Root 'libexec') -or
                    $EntryPath -eq (Join-Path $Root 'libexec\tb-markdown-reader.exe')) {
                    throw 'Downloaded payload has an unsafe bundled reader path.'
                }
                $SymbolicLinks += [pscustomobject]@{ Entry = $Entry; Path = $EntryPath; Name = $ArchiveName }
                continue
            }
            if ($ArchiveName.EndsWith('/')) {
                New-Item -ItemType Directory -Force -Path $EntryPath | Out-Null
                continue
            }
            $Parent = Split-Path -Parent $EntryPath
            New-Item -ItemType Directory -Force -Path $Parent | Out-Null
            $InputStream = $Entry.Open()
            $OutputStream = $null
            try {
                $OutputStream = [IO.File]::Open($EntryPath, [IO.FileMode]::CreateNew, [IO.FileAccess]::Write, [IO.FileShare]::None)
                $InputStream.CopyTo($OutputStream)
            } finally {
                if ($null -ne $OutputStream) {
                    $OutputStream.Dispose()
                }
                $InputStream.Dispose()
            }
        }
        foreach ($Link in $SymbolicLinks) {
            if ($Link.Entry.Length -gt 4096) {
                throw "Archive symbolic link $($Link.Name) has an oversized target."
            }
            $InputStream = $Link.Entry.Open()
            $Reader = $null
            try {
                $Reader = [IO.StreamReader]::new($InputStream, [Text.UTF8Encoding]::new($false), $true, 1024, $false)
                $Target = $Reader.ReadToEnd()
            } finally {
                if ($null -ne $Reader) {
                    $Reader.Dispose()
                } else {
                    $InputStream.Dispose()
                }
            }
            if ([string]::IsNullOrEmpty($Target) -or $Target.Contains([char]0) -or [IO.Path]::IsPathRooted($Target)) {
                throw "Archive symbolic link $($Link.Name) has an unsafe target."
            }
            $ResolvedTarget = [IO.Path]::GetFullPath((Join-Path (Split-Path -Parent $Link.Path) $Target))
            if ($ResolvedTarget -ne $Root -and -not $ResolvedTarget.StartsWith($RootPrefix, [StringComparison]::OrdinalIgnoreCase)) {
                throw "Archive symbolic link $($Link.Name) escapes the extraction root."
            }
            New-Item -ItemType Directory -Force -Path (Split-Path -Parent $Link.Path) | Out-Null
            New-Item -ItemType SymbolicLink -Path $Link.Path -Target $Target | Out-Null
        }
    } finally {
        $ArchiveObject.Dispose()
    }
}

# Keep the source ASCII-only for Windows PowerShell 5.1, which decodes
# BOM-less scripts with the active legacy code page.
$Banner = @'
###>   ###>##>   ##>    ########> ######>  ######> ##>     ######>  ######> ##>  ##>
####> ####|<##> ##+]    <==##+==]##+===##>##+===##>##|     ##+==##>##+===##><##>##+]
##+####+##| <####+]        ##|   ##|   ##|##|   ##|##|     ######+]##|   ##| <###+]
##|<##+]##|  <##+]         ##|   ##|   ##|##|   ##|##|     ##+==##>##|   ##| ##+##>
##| <=] ##|   ##|          ##|   <######+]<######+]#######>######+]<######+]##+] ##>
<=]     <=]   <=]          <=]    <=====]  <=====] <======]<=====]  <=====] <=]  <=]
'@
$Banner = $Banner.Replace('#', [char]0x2588).Replace('>', [char]0x2557).Replace('<', [char]0x255A).
    Replace('|', [char]0x2551).Replace('+', [char]0x2554).Replace(']', [char]0x255D).
    Replace('=', [char]0x2550)
$Banner | Write-Output

try {
    Start-Stage -Number 1 -Name 'prerequisites'
    $PrerequisiteFailures = @(Get-PrerequisiteFailures)
    if ($PrerequisiteFailures.Count -gt 0) {
        throw ($PrerequisiteFailures -join [Environment]::NewLine)
    }
    New-Item -ItemType Directory -Force -Path $DataRoot | Out-Null
    try {
        # The kernel closes and deletes this exclusive handle after a crash.
        $TransactionLock = [IO.FileStream]::new((Join-Path $DataRoot '.install.lock'),
            [IO.FileMode]::CreateNew, [IO.FileAccess]::ReadWrite, [IO.FileShare]::None,
            1, [IO.FileOptions]::DeleteOnClose)
    } catch [IO.IOException] {
        throw 'Another toolbox installer is running; retry when it finishes.'
    }
    if ($UpdateMode) {
        if ([string]::IsNullOrWhiteSpace($ExpectedVersion)) {
            throw 'TOOLBOX_EXPECTED_VERSION is required for updates.'
        }
        if (-not (Test-Path -LiteralPath $CurrentFile -PathType Leaf) -or -not (Test-Path -LiteralPath $WrapperPath -PathType Leaf)) {
            throw 'An active toolbox installation is required for updates.'
        }
        $CurrentVersion = (Get-Content -LiteralPath $CurrentFile -TotalCount 1).Trim()
        if ($CurrentVersion -eq $ExpectedVersion) {
            Show-PathGuide
            Write-Status -Kind SUCCESS -Message "Toolbox $CurrentVersion is already current."
            $InstallSucceeded = $true
            return
        }
    }
    if (-not $UpdateMode -and (Test-Path -LiteralPath $CurrentFile)) {
        $CurrentVersion = (Get-Content -LiteralPath $CurrentFile -TotalCount 1).Trim()
        Write-Status -Kind INFO -Message "my-toolbox $CurrentVersion is already installed. Run tb update to upgrade."
        Complete-Stage
        $VersionRoot = Join-Path $VersionsRoot $CurrentVersion
        Start-Stage -Number 7 -Name 'activation'
        Enable-ToolboxCompletion
        Enable-ToolboxPath
        Complete-Stage
        Show-PathGuide
        Write-Status -Kind SUCCESS -Message "Toolbox $CurrentVersion is ready."
        $InstallSucceeded = $true
        return
    }
    Complete-Stage

    Start-Stage -Number 2 -Name 'release lookup'
    $Tag = Get-LatestReleaseTag -Repository $Repository
    if ([string]::IsNullOrWhiteSpace($Tag)) {
        throw 'Latest my-toolbox release did not contain a tag.'
    }
    if ($Tag -notmatch '^v(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)$') {
        throw "Release tag is not a safe three-part version: $Tag"
    }
    $Version = $Tag.Substring(1)
    if ($UpdateMode -and $Version -cne $ExpectedVersion) {
        throw "Latest release $Version does not match expected version $ExpectedVersion."
    }
    $Archive = 'toolbox-windows-amd64.zip'
    $VersionRoot = Join-Path $VersionsRoot $Version
    if (Test-Path -LiteralPath $VersionRoot) {
        throw "Version directory already exists without an active installation: $VersionRoot"
    }
    Complete-Stage

    Start-Stage -Number 3 -Name 'download'
    $TemporaryRoot = Join-Path ([IO.Path]::GetTempPath()) ("my-toolbox-" + [Guid]::NewGuid())
    New-Item -ItemType Directory -Path $TemporaryRoot | Out-Null
    $BaseUrl = "https://github.com/$Repository/releases/download/$Tag"
    $ArchivePath = Join-Path $TemporaryRoot $Archive
    $ChecksumPath = "$ArchivePath.sha256"
    Invoke-WebRequest -Uri "$BaseUrl/$Archive" -OutFile $ArchivePath
    Invoke-WebRequest -Uri "$BaseUrl/$Archive.sha256" -OutFile $ChecksumPath
    Complete-Stage

    Start-Stage -Number 4 -Name 'checksum'
    $ChecksumFields = ((Get-Content -LiteralPath $ChecksumPath -Raw).Trim() -split '\s+')
    if ($ChecksumFields.Count -lt 2 -or $ChecksumFields[1] -ne $Archive) {
        throw "Checksum file does not identify $Archive."
    }
    $ActualChecksum = (Get-FileHash -LiteralPath $ArchivePath -Algorithm SHA256).Hash.ToLowerInvariant()
    if ($ActualChecksum -ne $ChecksumFields[0].ToLowerInvariant()) {
        throw "SHA-256 mismatch for $Archive."
    }
    Complete-Stage

    Start-Stage -Number 5 -Name 'extraction/validation'
    New-Item -ItemType Directory -Force -Path $VersionsRoot | Out-Null
    $StagingPayload = Join-Path $VersionsRoot (".install-$Version-" + [Guid]::NewGuid())
    $Payload = $StagingPayload
    Expand-ToolboxArchive -ArchivePath $ArchivePath -Destination $Payload
    $Required = @(
        'tb.exe',
        'libexec\tb-markdown-reader.exe',
        'commands.json',
        'packages\macros\autohotkey\press_key_after_x_ms.ahk',
        'packages\macros\autohotkey\press_key_after_x_ms.json',
        'packages\macros\autohotkey\paste_screenshot_path.ahk',
        'packages\macros\autohotkey\paste_screenshot_path.json',
        'version.txt',
        'completions\_tb',
        'completions\tb.bash',
        'completions\tb.ps1',
        'packages\agent-workspace-template\scripts\windows\install_codex.py',
        'packages\agent-workspace-template\scripts\windows\install_claude.py',
        'packages\agent-workspace-template\scripts\windows\install_antigravity.py',
        'packages\agent-workspace-template\scripts\windows\install_project.py',
        'packages\scripts\terminal\windows\setup_windows.ps1',
        'packages\scripts\terminal\windows\set_vscode_wsl_cwd.ps1',
        'packages\others\create_project_template.py'
    )
    foreach ($RelativePath in $Required) {
        if (-not (Test-Path -LiteralPath (Join-Path $Payload $RelativePath) -PathType Leaf)) {
            throw "Downloaded payload is missing $RelativePath."
        }
    }
    $ArticleRoot = Join-Path $Payload 'packages\search\articles'
    if (-not (Test-Path -LiteralPath $ArticleRoot -PathType Container)) {
        throw 'Downloaded payload is missing packages\search\articles.'
    }
    $PayloadVersion = (Get-Content -LiteralPath (Join-Path $Payload 'version.txt') -TotalCount 1).Trim()
    if ($PayloadVersion -ne $Version) {
        throw "Downloaded payload version $PayloadVersion does not match release $Version."
    }
    $ReaderDirectory = Get-Item -LiteralPath (Join-Path $Payload 'libexec') -Force
    $StagedReader = Get-Item -LiteralPath (Join-Path $Payload 'libexec\tb-markdown-reader.exe') -Force
    if (-not $ReaderDirectory.PSIsContainer -or
        ($ReaderDirectory.Attributes -band [IO.FileAttributes]::ReparsePoint) -or
        ($StagedReader.Attributes -band [IO.FileAttributes]::ReparsePoint)) {
        throw 'Downloaded payload has an unsafe bundled reader path.'
    }
    $ReaderExitCode = & $ReaderValidator $StagedReader.FullName @('--tb-self-check')
    if ($ReaderExitCode -ne 0) {
        throw "Bundled Markdown reader self-check failed with exit code $ReaderExitCode."
    }
    Complete-Stage

    Start-Stage -Number 6 -Name 'installation'
    New-Item -ItemType Directory -Force -Path $VersionsRoot, $WrapperRoot | Out-Null
    if (-not $UpdateMode) {
        $TemporaryWrapper = Join-Path $WrapperRoot ('.tb-' + [Guid]::NewGuid() + '.cmd')
        @(
            '@echo off',
            'setlocal',
            'set /p TOOLBOX_VERSION=<"%LOCALAPPDATA%\my-toolbox\current.txt"',
            '"%LOCALAPPDATA%\my-toolbox\versions\%TOOLBOX_VERSION%\tb.exe" %*'
        ) | Set-Content -LiteralPath $TemporaryWrapper -Encoding ascii
        if (Test-Path -LiteralPath $WrapperPath -PathType Container) {
            throw "Wrapper path is an existing directory: $WrapperPath"
        }
        if (Test-Path -LiteralPath $WrapperPath) {
            $SavedWrapperCandidate = Join-Path $WrapperRoot ('.tb-previous-' + [Guid]::NewGuid() + '.cmd')
            Move-Item -LiteralPath $WrapperPath -Destination $SavedWrapperCandidate
            $SavedWrapper = $SavedWrapperCandidate
        }
    }
    # Directory.Move is an atomic rename that rejects an existing destination.
    # Ownership is recorded only after that rename succeeds.
    [IO.Directory]::Move($StagingPayload, $VersionRoot)
    $PublishedVersion = $true
    $StagingPayload = $null
    if (-not $UpdateMode) {
        $PublishedWrapper = $true
        Move-Item -LiteralPath $TemporaryWrapper -Destination $WrapperPath
        $TemporaryWrapper = $null
    }
    Complete-Stage

    Start-Stage -Number 7 -Name 'activation'
    Enable-ToolboxCompletion
    $TemporaryCurrent = Join-Path $DataRoot 'current.txt.new'
    Set-Content -LiteralPath $TemporaryCurrent -Value $Version -Encoding ascii
    if ($UpdateMode) {
        $SavedCurrent = Join-Path $DataRoot ('.current-previous-' + [Guid]::NewGuid())
        [IO.File]::Replace($TemporaryCurrent, $CurrentFile, $SavedCurrent)
    } else {
        Move-Item -LiteralPath $TemporaryCurrent -Destination $CurrentFile
    }
    $Activated = $true
    $TemporaryCurrent = $null
    if (-not $UpdateMode) {
        Enable-ToolboxPath
    }
    Complete-Stage
    Show-PathGuide
    Write-Status -Kind SUCCESS -Message "Installed my-toolbox $Version."
    $InstallSucceeded = $true
} catch {
    $Failure = "Stage $CurrentStage/7: $CurrentStageName"
    Write-Status -Kind ERROR -Message $Failure
    throw "$Failure. $($_.Exception.Message)"
} finally {
    try {
    if (-not $InstallSucceeded) {
        foreach ($ProfileState in $PublishedProfiles) {
            if ($ProfileState.Existed) {
                [IO.File]::WriteAllBytes($ProfileState.Path, $ProfileState.OriginalBytes)
            } elseif (Test-Path -LiteralPath $ProfileState.Path) {
                Remove-Item -LiteralPath $ProfileState.Path -Force
            }
        }
        foreach ($ProfileState in $PublishedProfiles) {
            if (-not $ProfileState.ParentExisted -and (Test-Path -LiteralPath $ProfileState.Parent -PathType Container)) {
                Remove-Item -LiteralPath $ProfileState.Parent -ErrorAction SilentlyContinue
            }
        }
        if ($CompletionPublished -and (Test-Path -LiteralPath $CompletionRoot)) {
            Remove-Item -LiteralPath $CompletionRoot -Recurse -Force
        }
        if ($CompletionReplaced) {
            if (Test-Path -LiteralPath $CompletionRoot) {
                Remove-Item -LiteralPath $CompletionRoot -Recurse -Force
            }
            Move-Item -LiteralPath $SavedCompletionRoot -Destination $CompletionRoot
        }
        if ($Activated) {
            if ($null -ne $SavedCurrent -and (Test-Path -LiteralPath $SavedCurrent)) {
                # PowerShell 5.1 binds a null backup argument as an invalid empty path.
                $TemporaryCurrent = Join-Path $DataRoot 'current.txt.new'
                [IO.File]::Replace($SavedCurrent, $CurrentFile, $TemporaryCurrent)
                $SavedCurrent = $null
            } elseif (Test-Path -LiteralPath $CurrentFile) {
                Remove-Item -LiteralPath $CurrentFile -Force
            }
        }
        if ($PublishedWrapper -and (Test-Path -LiteralPath $WrapperPath)) {
            Remove-Item -LiteralPath $WrapperPath -Force
        }
        if ($null -ne $SavedWrapper -and (Test-Path -LiteralPath $SavedWrapper)) {
            Move-Item -LiteralPath $SavedWrapper -Destination $WrapperPath
        }
        if ($PublishedVersion -and (Test-Path -LiteralPath $VersionRoot)) {
            Remove-Item -LiteralPath $VersionRoot -Recurse -Force
        }
    } elseif ($null -ne $SavedWrapper -and (Test-Path -LiteralPath $SavedWrapper)) {
        Remove-Item -LiteralPath $SavedWrapper -Force
    }
    if ($InstallSucceeded -and $null -ne $SavedCompletionRoot -and (Test-Path -LiteralPath $SavedCompletionRoot)) {
        Remove-Item -LiteralPath $SavedCompletionRoot -Recurse -Force
    }
    if ($null -ne $TemporaryCurrent -and (Test-Path -LiteralPath $TemporaryCurrent)) {
        Remove-Item -LiteralPath $TemporaryCurrent -Force
    }
    if ($null -ne $SavedCurrent -and (Test-Path -LiteralPath $SavedCurrent)) {
        Remove-Item -LiteralPath $SavedCurrent -Force
    }
    if ($null -ne $TemporaryWrapper -and (Test-Path -LiteralPath $TemporaryWrapper)) {
        Remove-Item -LiteralPath $TemporaryWrapper -Force
    }
    if ($null -ne $StagingPayload -and (Test-Path -LiteralPath $StagingPayload)) {
        Remove-Item -LiteralPath $StagingPayload -Recurse -Force
    }
    if ($null -ne $TemporaryRoot -and (Test-Path -LiteralPath $TemporaryRoot)) {
        Remove-Item -LiteralPath $TemporaryRoot -Recurse -Force
    }
    } finally {
        if ($null -ne $TransactionLock) { $TransactionLock.Dispose() }
    }
}
