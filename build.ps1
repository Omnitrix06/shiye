# Windows x64. Build the private WebView2 helper and embed it in one Go executable.
[CmdletBinding()]
param(
    [string] $SdkArchive = '',
    [string] $OutputFile = 'shiye-windows-amd64.exe',
    [switch] $SkipIcon
)
$ErrorActionPreference = 'Stop'
Set-Location -LiteralPath $PSScriptRoot
$version = '1.0.3650.58'
$expected = '911A472128C82AC8BAA0C486C23342CC9DD6E7DC50D754E676726642CA065C60'
$work = Join-Path $PSScriptRoot '.dev'
$bin = Join-Path $PSScriptRoot 'browser\embedded'
New-Item -ItemType Directory -Force -Path $work,$bin | Out-Null
if (!$SdkArchive) {
    $SdkArchive = Join-Path $work "WebView2-$version.zip"
    if (!(Test-Path -LiteralPath $SdkArchive)) {
        Invoke-WebRequest -UseBasicParsing -Uri "https://api.nuget.org/v3-flatcontainer/microsoft.web.webview2/$version/microsoft.web.webview2.$version.nupkg" -OutFile $SdkArchive
    }
}
if ((Get-FileHash -LiteralPath $SdkArchive -Algorithm SHA256).Hash -ne $expected) {
    throw 'WebView2 package checksum mismatch'
}
Add-Type -AssemblyName System.IO.Compression.FileSystem
$package = [System.IO.Compression.ZipFile]::OpenRead((Resolve-Path -LiteralPath $SdkArchive).Path)
try {
    foreach ($entry in @('lib/net462/Microsoft.Web.WebView2.Core.dll','lib/net462/Microsoft.Web.WebView2.WinForms.dll','runtimes/win-x64/native/WebView2Loader.dll')) {
        $dest = Join-Path $bin ([System.IO.Path]::GetFileName($entry))
        [System.IO.Compression.ZipFileExtensions]::ExtractToFile($package.GetEntry($entry), $dest, $true)
    }
} finally { $package.Dispose() }
$csc = Join-Path $env:WINDIR 'Microsoft.NET\Framework64\v4.0.30319\csc.exe'
& $csc /nologo /optimize+ /codepage:65001 /target:winexe /platform:x64 "/out:$bin\ShiyeBrowser.exe" "/reference:$bin\Microsoft.Web.WebView2.Core.dll" "/reference:$bin\Microsoft.Web.WebView2.WinForms.dll" /reference:System.Web.Extensions.dll /resource:browser\collect.js,collect.js /resource:browser\transfer.js,transfer.js browser\Browser.cs
if ($LASTEXITCODE -ne 0) { throw 'Browser helper build failed' }
if (!$SkipIcon) {
    $toolArgs = @('simply','--icon','design/icon.png','--manifest','gui','--arch','amd64','--product-version','1.1.0','--file-version','1.1.0','--product-name','Shiye','--file-description','Shiye Web Resource Downloader')
    if (Get-Command go-winres -ErrorAction SilentlyContinue) { go-winres @toolArgs }
    else { go run github.com/tc-hib/go-winres@v0.3.3 @toolArgs }
    if ($LASTEXITCODE -ne 0) { throw 'Icon build failed. Use -SkipIcon to omit Explorer metadata.' }
}
go test -count=1 ./...
if ($LASTEXITCODE -ne 0) { throw 'Go tests failed' }
go vet ./...
if ($LASTEXITCODE -ne 0) { throw 'Go vet failed' }
go build -trimpath -buildvcs=false -ldflags='-s -w -H=windowsgui' -o $OutputFile .
if ($LASTEXITCODE -ne 0) { throw 'Go build failed' }
Get-FileHash -LiteralPath $OutputFile -Algorithm SHA256
