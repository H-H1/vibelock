# VibeLock 一键启动脚本
$ErrorActionPreference = 'Continue'
[Console]::OutputEncoding = [System.Text.Encoding]::UTF8

$ROOT = Split-Path -Parent $MyInvocation.MyCommand.Path
Set-Location $ROOT

$TS = Get-Date -Format 'yyyyMMdd_HHmmss'
$LOGDIR = Join-Path $ROOT 'logs'
if (-not (Test-Path $LOGDIR)) { New-Item -ItemType Directory -Path $LOGDIR | Out-Null }

$LOG_MAIN    = Join-Path $LOGDIR "run_${TS}.log"
$LOG_BACKEND = Join-Path $LOGDIR "backend_${TS}.log"
$LOG_WEBSITE = Join-Path $LOGDIR "website_${TS}.log"
$LOG_H5      = Join-Path $LOGDIR "h5_${TS}.log"

function Write-Log {
    param([string]$Msg)
    Write-Host $Msg
    Add-Content -Path $LOG_MAIN -Value $Msg -Encoding UTF8
}

Write-Log '============================================'
Write-Log "  VibeLock Startup [$TS]"
Write-Log "  Log: $LOG_MAIN"
Write-Log '============================================'
Write-Log ''

# --- 0. Clean ports ---
Write-Log '[0/3] Cleaning ports...'
@(8090, 5174, 5173) | ForEach-Object {
    Get-NetTCPConnection -LocalPort $_ -ErrorAction SilentlyContinue | ForEach-Object {
        Stop-Process -Id $_.OwningProcess -Force -ErrorAction SilentlyContinue
    }
}
Write-Log '      Ports cleaned'
Write-Log ''

# --- 1. Backend ---
Write-Log '[1/3] Backend...'
$hasGo = $null -ne (Get-Command 'go' -ErrorAction SilentlyContinue)
if ($hasGo) {
    $bDir = Join-Path $ROOT 'backend'
    Start-Process 'cmd.exe' '/k go run cmd\server\main.go' -WorkingDirectory $bDir -WindowStyle Minimized -RedirectStandardOutput $LOG_BACKEND -RedirectStandardError $LOG_BACKEND
    Write-Log '      Backend started (8090)'
} else {
    Write-Log '      [SKIP] Go not found'
}
Write-Log ''

# --- 2. Frontend deps ---
Write-Log '[2/3] Frontend deps...'
$fDir = Join-Path $ROOT 'frontend'
if (Test-Path (Join-Path $fDir 'node_modules')) {
    Write-Log '      Ready'
} else {
    Write-Log '      Installing...'
    Push-Location $fDir
    npm install 2>&1 | Out-File -Append -FilePath $LOG_MAIN -Encoding UTF8
    Pop-Location
    Write-Log '      Done'
}
Write-Log ''

# --- 3. Frontend servers ---
Write-Log '[3/3] Frontend servers...'
Write-Log '      Website: http://localhost:5174'
Write-Log '      H5:      http://localhost:5173'
Write-Log ''

$webCmd = "npm run dev:website >> `"$LOG_WEBSITE`" 2>&1"
$h5Cmd = "npm run dev:h5 >> `"$LOG_H5`" 2>&1"
Start-Process 'cmd.exe' -ArgumentList '/c', $webCmd -WorkingDirectory $fDir -WindowStyle Minimized
Start-Process 'cmd.exe' -ArgumentList '/c', $h5Cmd -WorkingDirectory $fDir -WindowStyle Minimized

Write-Log "      Web log: $LOG_WEBSITE"
Write-Log "      H5  log: $LOG_H5"
Write-Log ''
Write-Log '============================================'
Write-Log '  All started!'
Write-Log '============================================'
Write-Log ''

# --- Wait & open browser ---
Write-Log '  Waiting 12s...'
Start-Sleep 12
Write-Log '  Opening browser...'
Start-Process 'http://localhost:5174'
Write-Log ''

# --- Real-time log tail ---
Write-Log '============================================'
Write-Log '  Real-time log (Ctrl+C to stop)'
Write-Log '============================================'
Write-Log ''

$pos = @{ b = 0; w = 0; h = 0 }

function Read-New {
    param([string]$Path, [string]$Tag, [string]$K)
    if (-not (Test-Path $Path)) { return }
    $len = (Get-Item $Path).Length
    if ($len -le $pos[$K]) { return }
    $skip = $pos[$K]
    $pos[$K] = $len
    if ($skip -eq 0) { return }
    $fs = [IO.File]::Open($Path, 'Open', 'Read', 'ReadWrite')
    $fs.Seek($skip, 'Begin') | Out-Null
    $r = New-Object IO.StreamReader($fs, [Text.Encoding]::UTF8)
    while ($null -ne ($line = $r.ReadLine())) { Write-Host "$Tag $line" }
    $r.Close(); $fs.Close()
}

Get-Content $LOG_MAIN -Encoding UTF8 | ForEach-Object { Write-Host $_ }

while ($true) {
    Read-New $LOG_BACKEND '[BACKEND]' 'b'
    Read-New $LOG_WEBSITE '[WEBSITE]' 'w'
    Read-New $LOG_H5      '[H5]     ' 'h'
    Start-Sleep -Milliseconds 500
}
