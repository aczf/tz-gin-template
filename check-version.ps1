# 检查本地版本是否与上游一致
try {
    $localVersion = (Get-Content -LiteralPath (Join-Path $PSScriptRoot 'version.txt') -Raw -ErrorAction Stop).Trim()
    $remoteVersion = ([string](Invoke-RestMethod -Uri 'https://raw.githubusercontent.com/Asice-Cloud/tz-gin-template/master/version.txt' -TimeoutSec 10 -ErrorAction Stop)).Trim()
    if (!$localVersion -or !$remoteVersion) {
        throw '本地或远程版本文件为空'
    }
} catch {
    [Console]::Error.WriteLine("无法检查上游版本。$($_.Exception.Message)")
    exit 1
}

Write-Host "本地版本: $localVersion"
Write-Host "上游版本: $remoteVersion"

if ($localVersion -eq $remoteVersion) {
    Write-Host "本地版本与上游一致。"
} else {
    Write-Host "本地版本与上游不同。"
}
