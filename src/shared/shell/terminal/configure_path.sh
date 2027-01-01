#!/usr/bin/env bash
set -e
source "$TB_TERMINAL_MODULES/shared.sh"

configure_path() {
    if [[ ":$PATH:" != *":$HOME/.cargo/bin:"* ]]; then
        tb_info "Adding ~/.cargo/bin to PATH permanently"
        echo 'export PATH="$HOME/.cargo/bin:$PATH"' >> "$HOME/.bashrc"
        echo 'export PATH="$HOME/.cargo/bin:$PATH"' >> "$HOME/.zshrc" 2>/dev/null || true
    fi
}

run_step "PATH configuration" "configure_path"
