param(
    [ValidateSet('start','stop','restart','status','menu')]
    [string]$Action='start',
    [string]$Vault='example',
    [ValidateRange(1,65535)][int]$Port=8138,
    [switch]$NoBrowser
)
$ErrorActionPreference='Stop'
$exe=Join-Path $PSScriptRoot 'ObsiWiki.exe'
$url="http://127.0.0.1:$Port/"
function Get-WikiListener {
    $listeners=Get-NetTCPConnection -State Listen -LocalPort $Port -ErrorAction SilentlyContinue |
        Where-Object { $_.LocalAddress -in @('127.0.0.1','0.0.0.0','::') }
    foreach($socket in $listeners){
        $ownerProcess=Get-Process -Id $socket.OwningProcess -ErrorAction SilentlyContinue
        if(!$ownerProcess){continue}
        if($ownerProcess.Path -ne $exe -or $socket.LocalAddress -ne '127.0.0.1'){
            throw "端口 $Port 被其他服务占用 (PID $($socket.OwningProcess))，未停止该服务。"
        }
        return $ownerProcess
    }
}
function Test-WikiReady {
    try {
        $version=Invoke-RestMethod -Uri ($url+'api/version') -TimeoutSec 2
        return "$version" -match '^\d+$'
    } catch {return $false}
}
if($Action -eq 'menu'){
    $choice=Read-Host '1 启动或打开  2 停止  3 重启  4 状态  其他键退出'
    if($choice -notmatch '^[1-4]$'){exit 0}
    $Action=@('start','stop','restart','status')[[int]$choice-1]
}
$running=Get-WikiListener
if($Action -eq 'status'){
    if(!$running){Write-Host "未启动 $url"}
    elseif(Test-WikiReady){Write-Host "运行正常 $url PID $($running.Id)"}
    else{Write-Host "服务未响应 $url PID $($running.Id)"}
    exit 0
}
if($Action -ne 'stop'){
    if(![IO.Path]::IsPathRooted($Vault)){$Vault=Join-Path $PSScriptRoot $Vault}
    if(!(Test-Path -LiteralPath $Vault -PathType Container)){throw "找不到笔记目录 $Vault"}
    if(!(Test-Path -LiteralPath $exe -PathType Leaf)){throw "找不到 $exe"}
}
if($Action -in @('stop','restart')){
    if($running){
        Stop-Process -InputObject $running -Force
        if(!$running.WaitForExit(5000)){throw '停止超时'}
        $running=$null
    }
    if($Action -eq 'stop'){Write-Host "已停止 $url";exit 0}
}
if(!$running){
    $before=@($env:VAULT_DIR,$env:HOST,$env:PORT)
    $env:VAULT_DIR=$Vault
    $env:HOST='127.0.0.1'
    $env:PORT="$Port"
    $log=Join-Path $PSScriptRoot "ObsiWiki-$Port.log"
    try {
        $running=Start-Process -FilePath $exe -WorkingDirectory $PSScriptRoot -PassThru -WindowStyle Hidden -RedirectStandardError $log
    } finally {
        $env:VAULT_DIR,$env:HOST,$env:PORT=$before
    }
}
for($i=0;$i -lt 40;$i++){
    if($running.HasExited){throw "启动失败，请检查端口 $Port 和 ObsiWiki-$Port.log"}
    if((Test-WikiReady) -and (Get-WikiListener).Id -eq $running.Id){
        Write-Host "运行正常 $url PID $($running.Id)"
        if(!$NoBrowser){Start-Process -FilePath $url -WindowStyle Normal}
        exit 0
    }
    Start-Sleep -Milliseconds 250
}
throw "服务未就绪，请检查 ObsiWiki-$Port.log"
