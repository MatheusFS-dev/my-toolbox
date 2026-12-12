Set-StrictMode -Version Latest

function Test-CargoToolchain {
    & cargo --version *> $null
    return ($LASTEXITCODE -eq 0)
}

function Install-RustupWithWinget {
    & winget.exe install --id Rustlang.Rustup --exact --source winget --accept-source-agreements --accept-package-agreements | Out-Host
    return $LASTEXITCODE
}

function Set-DefaultRustToolchain {
    & rustup default stable | Out-Host
    return $LASTEXITCODE
}

function Test-MsvcBuildTools {
    # link.exe on PATH is not a reliable signal: Git for Windows ships an unrelated link.exe.
    $VsWhere = Join-Path ${env:ProgramFiles(x86)} 'Microsoft Visual Studio\Installer\vswhere.exe'
    if (-not (Test-Path -LiteralPath $VsWhere -PathType Leaf)) { return $false }
    $Found = & $VsWhere -latest -products * -requires Microsoft.VisualStudio.Component.VC.Tools.x86.x64 -property installationPath
    return -not [string]::IsNullOrWhiteSpace(($Found | Out-String))
}

function Install-MsvcBuildToolsWithWinget {
    & winget.exe install --id Microsoft.VisualStudio.2022.BuildTools --exact --source winget --accept-source-agreements --accept-package-agreements `
        --override '--passive --wait --norestart --add Microsoft.VisualStudio.Workload.VCTools --includeRecommended' | Out-Host
    return $LASTEXITCODE
}

function Test-PeImportInspector {
    return ($null -ne (Get-Command llvm-readobj -ErrorAction SilentlyContinue)) -or ($null -ne (Get-Command dumpbin -ErrorAction SilentlyContinue))
}

function Install-RustLlvmTools {
    # Returns the directory that holds llvm-readobj.exe after adding the rustup component.
    & rustup component add llvm-tools | Out-Host
    if ($LASTEXITCODE -ne 0) { throw "rustup could not add llvm-tools (exit status $LASTEXITCODE)." }
    $Sysroot = (& rustc --print sysroot | Out-String).Trim()
    return (Join-Path $Sysroot 'lib\rustlib\x86_64-pc-windows-msvc\bin')
}

function Initialize-ReaderBuildTools {
    <#
    .SYNOPSIS
    Ensures the PE import inspector and MSVC linker needed by the reader build exist.

    .DESCRIPTION
    Adds the rustup llvm-tools component when neither llvm-readobj nor dumpbin is available, and
    adds its directory to the process PATH. Offers to install the Visual Studio C++ Build Tools with
    winget (default yes) when the MSVC linker is missing. Throws an actionable error otherwise.
    #>
    param(
        [scriptblock]$InspectorProbe = ${function:Test-PeImportInspector},
        [scriptblock]$LlvmToolsInstaller = ${function:Install-RustLlvmTools},
        [scriptblock]$MsvcProbe = ${function:Test-MsvcBuildTools},
        [scriptblock]$WingetResolver = { Get-Command winget.exe -ErrorAction SilentlyContinue },
        [scriptblock]$MsvcInstaller = ${function:Install-MsvcBuildToolsWithWinget},
        [scriptblock]$Confirm = { param([string]$Question) Read-ToolboxYesNo -Question $Question -Default $true }
    )

    if (-not (& $InspectorProbe)) {
        Write-ToolboxInfo 'Adding the Rust llvm-tools component for PE import inspection...'
        $ToolsDir = & $LlvmToolsInstaller
        if (($env:Path -split ';') -notcontains $ToolsDir) { $env:Path = "$ToolsDir;$env:Path" }
        if (-not (& $InspectorProbe)) {
            throw "llvm-readobj was not found after adding llvm-tools (looked in $ToolsDir). Install LLVM or the MSVC Build Tools and retry."
        }
    }

    if (& $MsvcProbe) { return }
    $Manual = 'Install "Visual Studio Build Tools" with the "Desktop development with C++" workload (https://visualstudio.microsoft.com/visual-cpp-build-tools/), then retry.'
    Write-ToolboxWarn 'The MSVC C++ linker (Visual Studio Build Tools) is required to build the reader and was not found.'
    if ($null -eq (& $WingetResolver)) {
        throw "WinGet is not available for automatic installation. $Manual"
    }
    if (-not (& $Confirm 'Install the Visual Studio C++ Build Tools now with winget? This is a large download and asks for administrator approval.')) {
        throw "The MSVC linker is required and was not installed. $Manual"
    }
    Write-ToolboxInfo 'Installing the Visual Studio C++ Build Tools. This can take several minutes...'
    $ExitCode = [int](& $MsvcInstaller)
    if ($ExitCode -notin @(0, 3010, -1978335189)) {
        throw "WinGet could not install the Build Tools (exit status $ExitCode). $Manual"
    }
    if (-not (& $MsvcProbe)) {
        throw "The Build Tools installer finished but the C++ tools were not detected. Restart Windows or open a new terminal, then retry."
    }
    Write-ToolboxInfo 'MSVC C++ Build Tools are ready.'
}

function Initialize-RustToolchain {
    <#
    .SYNOPSIS
    Makes cargo available to the current process, installing Rust with the user's consent.

    .DESCRIPTION
    Returns immediately when cargo resolves. Otherwise adds an existing rustup bin directory to the
    process PATH, or asks to install Rustlang.Rustup with winget (default yes). Throws an actionable
    error when cargo is still unavailable, including when the user declines.
    #>
    param(
        [string]$CargoBin = (Join-Path $env:USERPROFILE '.cargo\bin'),
        [scriptblock]$CargoResolver = { Get-Command cargo -ErrorAction SilentlyContinue },
        [scriptblock]$WingetResolver = { Get-Command winget.exe -ErrorAction SilentlyContinue },
        [scriptblock]$ToolchainProbe = ${function:Test-CargoToolchain},
        [scriptblock]$RustupInstaller = ${function:Install-RustupWithWinget},
        [scriptblock]$ToolchainSetup = ${function:Set-DefaultRustToolchain},
        [scriptblock]$Confirm = { param([string]$Question) Read-ToolboxYesNo -Question $Question -Default $true }
    )

    $Manual = 'Install Rust from https://rustup.rs (or run: winget install Rustlang.Rustup), open a new terminal, and retry.'
    $AddCargoBin = {
        if ((Test-Path -LiteralPath $CargoBin -PathType Container) -and (($env:Path -split ';') -notcontains $CargoBin)) {
            $env:Path = "$CargoBin;$env:Path"
        }
    }

    if ($null -ne (& $CargoResolver)) { return }
    & $AddCargoBin
    if ($null -ne (& $CargoResolver)) {
        Write-ToolboxInfo "Found cargo in $CargoBin and added it to this session's PATH."
        return
    }

    Write-ToolboxWarn 'Cargo (Rust) is required to build the bundled Markdown reader and was not found.'
    if ($null -eq (& $WingetResolver)) {
        throw "WinGet is not available for automatic installation. $Manual"
    }
    if (-not (& $Confirm 'Install Rust now with winget (Rustlang.Rustup)?')) {
        throw "Rust is required and was not installed. $Manual"
    }

    Write-ToolboxInfo 'Installing Rust with winget. This can take a few minutes...'
    $ExitCode = [int](& $RustupInstaller)
    if ($ExitCode -notin @(0, -1978335189)) {
        throw "WinGet could not install Rust (exit status $ExitCode). $Manual"
    }
    & $AddCargoBin
    if ($null -eq (& $CargoResolver)) {
        throw "Rust was installed but cargo is not visible to this session. Open a new terminal and retry."
    }
    if (-not (& $ToolchainProbe)) {
        Write-ToolboxInfo 'Installing the default stable Rust toolchain...'
        if ([int](& $ToolchainSetup) -ne 0 -or -not (& $ToolchainProbe)) {
            throw "The Rust toolchain could not be initialized. Run 'rustup default stable', then retry."
        }
    }
    Write-ToolboxInfo 'Rust is ready.'
}
