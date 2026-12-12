$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest

$RepositoryRoot = Split-Path -Parent (Split-Path -Parent $PSScriptRoot)
. (Join-Path $RepositoryRoot 'assets/payload/packages/scripts/terminal/windows/modules/output.ps1')
Initialize-ToolboxOutput -ToolName 'download-reader-test'
. (Join-Path $PSScriptRoot 'download-release-reader.ps1')

$TestRoot = Join-Path ([IO.Path]::GetTempPath()) ('reader-download-test-' + [Guid]::NewGuid())
New-Item -ItemType Directory -Path $TestRoot | Out-Null
$TemporaryBefore = @(Get-ChildItem ([IO.Path]::GetTempPath()) -Directory -Filter 'my-toolbox-reader-*' | ForEach-Object FullName)
$script:Mode = 'good'
$script:Tag = 'v9.9.9'
$script:ApiCalls = 0

try {
    $Payload = Join-Path $TestRoot 'payload'
    New-Item -ItemType Directory -Path (Join-Path $Payload 'libexec') | Out-Null
    Set-Content -LiteralPath (Join-Path $Payload 'libexec\tb-markdown-reader.exe') -Value 'reader fixture' -Encoding ascii
    $FixtureArchive = Join-Path $TestRoot 'toolbox-windows-amd64.zip'
    Compress-Archive -Path (Join-Path $Payload '*') -DestinationPath $FixtureArchive
    $FixtureDigest = (Get-FileHash -LiteralPath $FixtureArchive -Algorithm SHA256).Hash.ToLowerInvariant()
    $EmptyDirectory = Join-Path $TestRoot 'empty'
    New-Item -ItemType Directory -Path $EmptyDirectory | Out-Null
    Set-Content -LiteralPath (Join-Path $EmptyDirectory 'unrelated.txt') -Value 'no reader here' -Encoding ascii
    $FixtureNoReaderArchive = Join-Path $TestRoot 'no-reader.zip'
    Compress-Archive -Path (Join-Path $EmptyDirectory '*') -DestinationPath $FixtureNoReaderArchive
    $FixtureNoReaderDigest = (Get-FileHash -LiteralPath $FixtureNoReaderArchive -Algorithm SHA256).Hash.ToLowerInvariant()

    function Invoke-RestMethod { param([string]$Uri) $script:ApiCalls++; throw '403 API rate limit exceeded' }
    function Invoke-WebRequest {
        param([string]$Uri, [string]$OutFile, [string]$Method, [switch]$UseBasicParsing)
        if ($Uri -like 'https://api.github.com/*') { $script:ApiCalls++; throw '403 API rate limit exceeded' }
        if ($Uri.EndsWith('/releases/latest')) {
            $Final = [Uri]"https://github.com/MatheusFS-dev/my-toolbox/releases/tag/$script:Tag"
            return [pscustomobject]@{ BaseResponse = [pscustomobject]@{ ResponseUri = $Final } }
        }
        $UseNoReader = $script:Mode -eq 'no-reader'
        if ($Uri.EndsWith('.sha256')) {
            $Sum = if ($script:Mode -eq 'bad') { '0' * 64 } elseif ($UseNoReader) { $FixtureNoReaderDigest } else { $FixtureDigest }
            Set-Content -LiteralPath $OutFile -Value "$Sum  toolbox-windows-amd64.zip" -Encoding ascii
        } else {
            Copy-Item -LiteralPath $(if ($UseNoReader) { $FixtureNoReaderArchive } else { $FixtureArchive }) -Destination $OutFile
        }
    }

    function Assert-Throws {
        param([scriptblock]$Action, [string]$Pattern, [string]$Name)
        try { & $Action } catch {
            if ($_.Exception.Message -notmatch $Pattern) { throw "$Name failed with the wrong error: $($_.Exception.Message)" }
            return
        }
        throw "$Name did not fail."
    }

    Write-Host 'Case: successful download'
    $Destination = Join-Path $TestRoot 'out\tb-markdown-reader.exe'
    New-Item -ItemType Directory -Path (Split-Path -Parent $Destination) | Out-Null
    Save-ReleaseReader -Destination $Destination
    if ((Get-Content -LiteralPath $Destination -Raw).Trim() -cne 'reader fixture') { throw 'Extracted reader content is wrong.' }
    if ($script:ApiCalls -ne 0) { throw 'The REST API was called.' }

    Write-Host 'Case: checksum mismatch'
    $script:Mode = 'bad'
    $Bad = Join-Path $TestRoot 'out\bad.exe'
    Assert-Throws { Save-ReleaseReader -Destination $Bad } 'Checksum mismatch' 'checksum mismatch'
    if (Test-Path -LiteralPath $Bad) { throw 'A reader was written despite a checksum mismatch.' }

    Write-Host 'Case: archive without reader'
    $script:Mode = 'no-reader'
    Assert-Throws { Save-ReleaseReader -Destination (Join-Path $TestRoot 'out\none.exe') } 'does not contain libexec/tb-markdown-reader.exe' 'missing reader'

    Write-Host 'Case: unsafe tag'
    $script:Mode = 'good'
    $script:Tag = 'v1.2.3-evil'
    Assert-Throws { Get-LatestReleaseTag -Repository 'MatheusFS-dev/my-toolbox' } 'not a safe three-part version' 'unsafe tag'
    $script:Tag = 'v2.3.1'
    if ((Get-LatestReleaseTag -Repository 'MatheusFS-dev/my-toolbox') -cne 'v2.3.1') { throw 'Tag lookup returned the wrong tag.' }

    $TemporaryAfter = @(Get-ChildItem ([IO.Path]::GetTempPath()) -Directory -Filter 'my-toolbox-reader-*' | ForEach-Object FullName)
    $Leaked = @($TemporaryAfter | Where-Object { $_ -notin $TemporaryBefore })
    if ($Leaked.Count -gt 0) { throw "Temporary directories leaked: $Leaked" }
    Write-Host 'download-release-reader tests passed'
} finally {
    Remove-Item -LiteralPath $TestRoot -Recurse -Force -ErrorAction SilentlyContinue
}
