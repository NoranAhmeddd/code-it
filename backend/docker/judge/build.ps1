param(
    [string]$VersionOverride = "",
    [string]$Language = ""
)

$ErrorActionPreference = "Stop"
$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$ManifestPath = Join-Path $ScriptDir "versions.json"
$Manifest = Get-Content -Raw -Path $ManifestPath | ConvertFrom-Json

$Targets = if ($Language) { @($Language.ToLower()) } else { @("cpp", "python", "java") }

foreach ($Key in $Targets) {
    $Spec = $Manifest.images.$Key
    if (-not $Spec) {
        throw "Unknown language key '$Key' in versions.json"
    }
    $Ver = if ($VersionOverride) { $VersionOverride } else { $Spec.version }
    $ImageTag = "$($Spec.repository):$Ver"
    $LatestTag = "$($Spec.repository):latest"
    $DockerfilePath = Join-Path $ScriptDir $Spec.dockerfile

    Write-Host "Building $ImageTag from $($Spec.dockerfile)..."
    docker build `
        --build-arg "IMAGE_VERSION=$Ver" `
        -t $ImageTag `
        -t $LatestTag `
        -f $DockerfilePath `
        $ScriptDir
    if ($LASTEXITCODE -ne 0) {
        throw "Failed to build $ImageTag"
    }
}

Write-Host "Judge image build completed."
