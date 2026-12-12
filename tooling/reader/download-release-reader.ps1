Set-StrictMode -Version Latest

function Get-LatestReleaseTag {
    <#
    .SYNOPSIS
    Resolves the latest release tag from the github.com redirect, which avoids the REST API rate limit.
    #>
    param([Parameter(Mandatory = $true)][string]$Repository)

    $Response = Invoke-WebRequest -Uri "https://github.com/$Repository/releases/latest" -Method Head -UseBasicParsing
    $Base = $Response.BaseResponse
    # Windows PowerShell 5.1 exposes ResponseUri, PowerShell 7 exposes RequestMessage.RequestUri.
    $Final = if ($Base.PSObject.Properties['ResponseUri']) { $Base.ResponseUri } else { $Base.RequestMessage.RequestUri }
    if ($null -eq $Final -or ([Uri]$Final).AbsolutePath -notmatch '/releases/tag/([^/]+)$') {
        throw "Latest release redirect did not resolve to a tag: $Final"
    }
    $Tag = [Uri]::UnescapeDataString($Matches[1])
    if ($Tag -notmatch '^v(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)$') {
        throw "Release tag is not a safe three-part version: $Tag"
    }
    return $Tag
}

function Save-ReleaseReader {
    <#
    .SYNOPSIS
    Downloads the latest release archive, verifies its SHA-256 digest, and extracts only the prebuilt Markdown reader.

    .PARAMETER Destination
    Full path of the reader executable to create.
    #>
    param(
        [string]$Repository = 'MatheusFS-dev/my-toolbox',
        [Parameter(Mandatory = $true)][string]$Destination
    )

    $ProgressPreference = 'SilentlyContinue'
    $Archive = 'toolbox-windows-amd64.zip'
    $Member = 'libexec/tb-markdown-reader.exe'
    $Tag = Get-LatestReleaseTag -Repository $Repository
    Write-ToolboxInfo "Downloading $Archive from release $Tag..."
    $Temporary = Join-Path ([IO.Path]::GetTempPath()) ('my-toolbox-reader-' + [Guid]::NewGuid())
    New-Item -ItemType Directory -Path $Temporary | Out-Null
    try {
        $ArchivePath = Join-Path $Temporary $Archive
        $ChecksumPath = "$ArchivePath.sha256"
        $BaseUrl = "https://github.com/$Repository/releases/download/$Tag"
        Invoke-WebRequest -Uri "$BaseUrl/$Archive" -OutFile $ArchivePath -UseBasicParsing
        Invoke-WebRequest -Uri "$BaseUrl/$Archive.sha256" -OutFile $ChecksumPath -UseBasicParsing

        Write-ToolboxInfo 'Verifying the download checksum...'
        $Expected = ((Get-Content -LiteralPath $ChecksumPath -TotalCount 1) -split '\s+')[0].ToLowerInvariant()
        $Actual = (Get-FileHash -LiteralPath $ArchivePath -Algorithm SHA256).Hash.ToLowerInvariant()
        if ($Expected -notmatch '^[0-9a-f]{64}$' -or $Actual -cne $Expected) {
            throw "Checksum mismatch for $Archive (expected $Expected, got $Actual)."
        }

        Write-ToolboxInfo 'Extracting the Markdown reader...'
        Add-Type -AssemblyName System.IO.Compression.FileSystem
        $Zip = [IO.Compression.ZipFile]::OpenRead($ArchivePath)
        try {
            $Entry = @($Zip.Entries | Where-Object { $_.FullName.Replace('\', '/') -ceq $Member }) | Select-Object -First 1
            if ($null -eq $Entry) { throw "The release archive does not contain $Member." }
            [IO.Compression.ZipFileExtensions]::ExtractToFile($Entry, $Destination, $true)
        } finally {
            $Zip.Dispose()
        }
    } finally {
        Remove-Item -LiteralPath $Temporary -Recurse -Force -ErrorAction SilentlyContinue
    }
}
