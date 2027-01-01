$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest

$RepositoryRoot = $PSScriptRoot
. (Join-Path $RepositoryRoot 'src/shared/powershell/output.ps1')
Initialize-ToolboxOutput -ToolName 'install-local'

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

$Stage = $null
try {
    if ($env:OS -ne 'Windows_NT' -or [Environment]::GetEnvironmentVariable('PROCESSOR_ARCHITECTURE') -ne 'AMD64') {
        throw 'Local installation supports native Windows x64.'
    }
    if ($null -eq (Get-Command go -ErrorAction SilentlyContinue)) {
        throw 'Go 1.25.8 is required. Install it and retry.'
    }
    $DataRoot = Join-Path $env:LOCALAPPDATA 'my-toolbox'
    $VersionsRoot = Join-Path $DataRoot 'versions'
    $CurrentFile = Join-Path $DataRoot 'current.txt'
    $WrapperRoot = Join-Path $DataRoot 'bin'
    $Wrapper = Join-Path $WrapperRoot 'tb.cmd'
    $Current = ''
    if (Test-Path -LiteralPath $CurrentFile) {
        $Current = (Get-Content -LiteralPath $CurrentFile -TotalCount 1).Trim()
    }
    $BaseVersion = ''
    if ($Current -match '^([0-9]+\.[0-9]+\.[0-9]+)') { $BaseVersion = $Matches[1] }
    # A local build is never numbered below the release floor: install.ps1
    # refuses to install over a 2.x version.
    $Floor = (Get-Content -LiteralPath (Join-Path $RepositoryRoot 'src/release/minimum-version') -TotalCount 1).Trim()
    if (-not $BaseVersion -or $BaseVersion -eq '0.0.0') {
        # First install, or a 0.0.0 placeholder from an earlier offline install: base the local version on the latest release so version
        # comparisons are not made against a 0.0.0 placeholder.
        try {
            $Location = 'https://github.com/MatheusFS-dev/my-toolbox/releases/latest'
            $Response = Invoke-WebRequest -Uri $Location -Method Head -UseBasicParsing
            $Resolved = if ($Response.BaseResponse.PSObject.Properties['ResponseUri']) { $Response.BaseResponse.ResponseUri } else { $Response.BaseResponse.RequestMessage.RequestUri }
            if ([string]$Resolved -notmatch '/releases/tag/v([0-9]+\.[0-9]+\.[0-9]+)$') { throw 'The latest release redirect did not resolve to a tag.' }
            $BaseVersion = $Matches[1]
        } catch {
            Write-ToolboxWarn "Could not resolve the latest release; using $Floor as the local version base. $($_.Exception.Message)"
            $BaseVersion = $Floor
        }
    }
    if ([int]$BaseVersion.Split('.')[0] -lt [int]$Floor.Split('.')[0]) { $BaseVersion = $Floor }
    $Version = '{0}-local.{1}' -f $BaseVersion, [DateTime]::UtcNow.ToString('yyyyMMddHHmmss')
    $VersionRoot = Join-Path $VersionsRoot $Version
    if (Test-Path -LiteralPath $VersionRoot) { throw "Local version $Version already exists. Retry after one second." }
    [void](New-Item -ItemType Directory -Force -Path $VersionsRoot, $WrapperRoot)
    $Stage = Join-Path $VersionsRoot ('.install-{0}.{1}' -f $Version, [Guid]::NewGuid().ToString('N'))
    [void](New-Item -ItemType Directory -Path $Stage)
    Write-ToolboxInfo 'Building and staging the local toolbox...'
    # The same files and exclusions as src/release/stage-payload.sh.
    Copy-Item -LiteralPath (Join-Path $RepositoryRoot 'src/tb/commands.json') -Destination $Stage
    Copy-Item -LiteralPath (Join-Path $RepositoryRoot 'src/cli/completions') -Destination $Stage -Recurse
    foreach ($Part in @(@('src/tb', 'tools'), @('src/shared', 'shared'))) {
        $Target = Join-Path $Stage $Part[1]
        [void](New-Item -ItemType Directory -Path $Target)
        Get-ChildItem -LiteralPath (Join-Path $RepositoryRoot $Part[0]) -Force | Where-Object { $_.Name -ne 'commands.json' } | ForEach-Object {
            Copy-Item -LiteralPath $_.FullName -Destination $Target -Recurse -Force
        }
        Get-ChildItem -LiteralPath $Target -Force -Recurse | Where-Object {
            $_.Name -in @('.git', '__pycache__', 'testdata') -or $_.Extension -in @('.go', '.pyc', '.pyo')
        } | Sort-Object { $_.FullName.Length } -Descending | ForEach-Object {
            Remove-Item -LiteralPath $_.FullName -Recurse -Force
        }
    }
    $Gui = Join-Path $Stage 'tools/overleaf-sync/gui'
    if (Test-Path -LiteralPath $Gui) { Remove-Item -LiteralPath $Gui -Recurse -Force }
    Get-ChildItem -LiteralPath (Join-Path $Stage 'tools'), (Join-Path $Stage 'shared') -Directory -Force -Recurse |
        Sort-Object { $_.FullName.Length } -Descending |
        Where-Object { -not (Get-ChildItem -LiteralPath $_.FullName -Force) } |
        ForEach-Object { Remove-Item -LiteralPath $_.FullName -Force }
    [IO.File]::WriteAllText((Join-Path $Stage 'version.txt'), "$Version`n", [Text.UTF8Encoding]::new($false))
    Push-Location $RepositoryRoot
    try {
        & go build -trimpath -ldflags "-s -w -X main.version=$Version" -o (Join-Path $Stage 'tb.exe') ./src/cli
    } finally {
        Pop-Location
    }
    if ($LASTEXITCODE -ne 0) { throw 'Go build failed; the active version was not changed.' }
    & (Join-Path $Stage 'tb.exe') help | Out-Null
    if ($LASTEXITCODE -ne 0) { throw 'Local toolbox smoke test failed; the active version was not changed.' }

    Write-ToolboxInfo 'Activating the local toolbox version...'
    Move-Item -LiteralPath $Stage -Destination $VersionRoot
    $Stage = $null
    if (-not (Test-Path -LiteralPath $Wrapper)) {
        $WrapperText = "@echo off`r`nsetlocal`r`nset /p TOOLBOX_VERSION=<`"%LOCALAPPDATA%\my-toolbox\current.txt`"`r`n`"%LOCALAPPDATA%\my-toolbox\versions\%TOOLBOX_VERSION%\tb.exe`" %*`r`n"
        [IO.File]::WriteAllText($Wrapper, $WrapperText, [Text.Encoding]::ASCII)
    }
    $Candidate = Join-Path $DataRoot ('.current.' + [Guid]::NewGuid().ToString('N'))
    [IO.File]::WriteAllText($Candidate, "$Version`n", [Text.Encoding]::ASCII)
    Move-Item -LiteralPath $Candidate -Destination $CurrentFile -Force
    $PathParts = @([Environment]::GetEnvironmentVariable('Path', 'User') -split ';')
    if ($PathParts -notcontains $WrapperRoot) {
        [Environment]::SetEnvironmentVariable('Path', (($PathParts + $WrapperRoot) -join ';').Trim(';'), 'User')
    }
    if (($env:Path -split ';') -notcontains $WrapperRoot) { $env:Path += ";$WrapperRoot" }
    Show-PathGuide
    Write-ToolboxSuccess "Installed local toolbox $Version. Run tb version to verify it."
} catch {
    Write-ToolboxError $_.Exception.Message
    exit 1
} finally {
    if ($Stage -and (Test-Path -LiteralPath $Stage)) { Remove-Item -LiteralPath $Stage -Recurse -Force }
}
