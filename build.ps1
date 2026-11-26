# 构建 DocBridge，并自动把版本号尾数 +1（VERSION 是唯一版本来源）。
#
# 用法：
#   .\build.ps1               # 编译免安装版 DocBridge.exe，版本自动 +1
#   .\build.ps1 -Nsis         # 编译并生成安装包（内置 md2 时先放到 build\bin）
#   .\build.ps1 -NoIncrement  # 只编译，不改变版本号
#   .\build.ps1 -Version 1.0.0 # 指定版本号编译（不 +1）
[CmdletBinding()]
param(
    [switch]$Nsis,
    [switch]$NoIncrement,
    [string]$Version,
    [string]$Platform = "windows/amd64"
)

$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $MyInvocation.MyCommand.Path
$versionFile = Join-Path $root "VERSION"
$wailsFile = Join-Path $root "wails.json"

# 读取并校验当前版本
$current = (Get-Content $versionFile -Raw).Trim()
if ($current -notmatch '^(?<major>\d+)\.(?<minor>\d+)\.(?<patch>\d+)$') {
    throw "VERSION 内容不是 x.y.z 格式：$current"
}

# 校验平台名：非法平台时 wails 只打印 "not supported - skipping" 并以 0 退出，
# 会造成"构建完成"但无产物的假成功，所以这里提前拦截。
$supportedPlatforms = @(
    "darwin", "darwin/amd64", "darwin/arm64", "darwin/universal",
    "linux", "linux/amd64", "linux/arm64", "linux/arm",
    "windows", "windows/amd64", "windows/arm64", "windows/386"
)
if ($supportedPlatforms -notcontains $Platform) {
    throw "不支持的平台：$Platform（可用：$($supportedPlatforms -join '、')）"
}

$previous = $current
if ($Version) {
    if ($Version -notmatch '^\d+\.\d+\.\d+$') {
        throw "-Version 需要 x.y.z 格式：$Version"
    }
    $current = $Version
} elseif (-not $NoIncrement) {
    $current = "$($Matches['major']).$($Matches['minor']).$([int]$Matches['patch'] + 1)"
}

function Write-Version([string]$value) {
    [System.IO.File]::WriteAllText($versionFile, "$value", [System.Text.Encoding]::ASCII)
    # 安装包 / exe 文件属性里的版本号来自 wails.json
    $json = [System.IO.File]::ReadAllText($wailsFile)
    $json = [regex]::Replace($json, '("productVersion"\s*:\s*")[^"]*(")', "`${1}$value`${2}")
    [System.IO.File]::WriteAllText($wailsFile, $json, [System.Text.UTF8Encoding]::new($false))
}

Write-Version $current
Write-Host "DocBridge version: $previous -> $current"

$wailsArgs = @("build", "-platform", $Platform)
if ($Nsis) { $wailsArgs += "-nsis" }

try {
    & wails @wailsArgs
    if ($LASTEXITCODE -ne 0) { throw "wails build 失败，退出码 $LASTEXITCODE" }
} catch {
    # 构建失败时回滚版本号，避免版本号空跳
    Write-Version $previous
    Write-Host "构建失败，版本号已回滚为 $previous"
    throw
}

Write-Host "构建完成：$current（VERSION 与 wails.json 已同步）"
