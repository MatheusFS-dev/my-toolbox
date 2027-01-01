# Interactively run or observe the existing release controller on Windows.

$ErrorActionPreference = 'Stop'
$RepositoryRoot = $PSScriptRoot
. (Join-Path $RepositoryRoot 'src/shared/powershell/output.ps1')
Initialize-ToolboxOutput release

if ($args.Count -ne 0) {
    Write-ToolboxError 'release.ps1 is interactive. Run it without arguments.'
    exit 2
}

$GitCommand = Get-Command git.exe -ErrorAction SilentlyContinue
if (-not $GitCommand) {
    Write-ToolboxError 'Git for Windows is required.'
    exit 1
}
$GitRoot = Split-Path -Parent (Split-Path -Parent $GitCommand.Source)
$BashPath = Join-Path $GitRoot 'bin/bash.exe'
if (-not (Test-Path -LiteralPath $BashPath -PathType Leaf)) {
    Write-ToolboxError 'Git Bash is required. Install Git for Windows with Git Bash.'
    exit 1
}

while ($true) {
    $ControllerArguments = $null
    Write-ToolboxMenu 'Choose release action' @(
        '1. Release current changes'
        '2. Watch an existing release'
    )
    $Action = [Console]::ReadLine()
    if ($null -eq $Action) {
        Write-ToolboxError 'Release action input closed.'
        exit 1
    }
    switch ($Action) {
        '1' {
            $Message = Read-ToolboxRequired 'Release message (required)'
            Push-Location -LiteralPath $RepositoryRoot
            try {
                $VersionReport = @(& $BashPath 'src/release/controller.sh' --suggest-version)
                $SuggestStatus = $LASTEXITCODE
            } finally {
                Pop-Location
            }
            if ($SuggestStatus -ne 0) { exit 1 }
            $SuggestedVersion, $MinimumVersion = ($VersionReport[-1] -split ' ')
            while ($true) {
                Write-ToolboxPrompt "Release version (Enter for ${SuggestedVersion}):"
                $ReleaseVersion = [Console]::ReadLine()
                if ($null -eq $ReleaseVersion) {
                    Write-ToolboxError 'Release version input closed.'
                    exit 1
                }
                $ReleaseVersion = $ReleaseVersion.Trim()
                if ($ReleaseVersion -eq '') { $ReleaseVersion = $SuggestedVersion }
                if ($ReleaseVersion -notmatch '^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$') {
                    Write-ToolboxWarn 'Enter a version as X.Y.Z, such as 2.1.0.'
                    continue
                }
                if ([version]$ReleaseVersion -lt [version]$MinimumVersion) {
                    Write-ToolboxWarn "Version $ReleaseVersion must be $MinimumVersion or higher (greater than the latest release)."
                    continue
                }
                if ($ReleaseVersion -eq $SuggestedVersion) { break }
                $VersionParts = $ReleaseVersion -split '\.'
                $NextVersion = '{0}.{1}.{2}' -f $VersionParts[0], $VersionParts[1], ([int]$VersionParts[2] + 1)
                Write-ToolboxInfo "Version $ReleaseVersion differs from the suggested ${SuggestedVersion}."
                Write-ToolboxInfo "This release will publish as ${ReleaseVersion}."
                Write-ToolboxInfo "The floor will change to $ReleaseVersion, so the next release will be suggested as ${NextVersion}."
                if (Read-ToolboxYesNo 'Apply?' $true) { break }
            }
            $ControllerArguments = @('--message', $Message, '--version', $ReleaseVersion)
            break
        }
        '2' {
            $Sha = Read-ToolboxRequired 'Commit SHA to watch (required)'
            $ControllerArguments = @('--watch', $Sha)
            break
        }
        default {
            Write-ToolboxWarn 'Choose 1 to release current changes or 2 to watch an existing release.'
        }
    }
    if ($null -ne $ControllerArguments) { break }
}

$PreviousLocation = Get-Location
try {
    Set-Location -LiteralPath $RepositoryRoot
    & $BashPath 'src/release/controller.sh' @ControllerArguments
    exit $LASTEXITCODE
} finally {
    Set-Location -LiteralPath $PreviousLocation.Path
}
