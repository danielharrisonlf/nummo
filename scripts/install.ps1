# Instala a ultima versao do Nummo no Windows em %LOCALAPPDATA%\Nummo.
#
#   irm https://raw.githubusercontent.com/danielharrisonlf/nummo/main/scripts/install.ps1 | iex
#
# Variaveis opcionais:
#   NUMMO_INSTALL_DIR  pasta de destino (padrao: %LOCALAPPDATA%\Nummo)
#   NUMMO_VERSION      versao especifica, ex.: v0.2.0 (padrao: ultima)
#   NUMMO_NO_PATH=1    nao adiciona a pasta ao PATH do usuario
#   NUMMO_DOWNLOAD_URL base alternativa dos arquivos (espelho ou teste local)
# Os nomes legados FINFLOW_* (antes FinFlow) valem quando os NUMMO_* nao estao definidos.
# Mensagens sem acentos de proposito: o Windows PowerShell 5.1 le scripts sem BOM como ANSI.
$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
[Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12

$repo = 'danielharrisonlf/nummo'
foreach ($name in 'INSTALL_DIR', 'VERSION', 'NO_PATH', 'DOWNLOAD_URL') {
  if (-not [Environment]::GetEnvironmentVariable("NUMMO_$name")) {
    $legacy = [Environment]::GetEnvironmentVariable("FINFLOW_$name")
    if ($legacy) { [Environment]::SetEnvironmentVariable("NUMMO_$name", $legacy) }
  }
}
$installDir = if ($env:NUMMO_INSTALL_DIR) { $env:NUMMO_INSTALL_DIR } else { Join-Path $env:LOCALAPPDATA 'Nummo' }
# Pasta padrao das instalacoes com o nome legado (antes FinFlow).
$legacyDir = Join-Path $env:LOCALAPPDATA 'FinFlow'
$baseUrl = if ($env:NUMMO_DOWNLOAD_URL) {
  $env:NUMMO_DOWNLOAD_URL.TrimEnd('/')
} elseif ($env:NUMMO_VERSION) {
  "https://github.com/$repo/releases/download/$($env:NUMMO_VERSION)"
} else {
  "https://github.com/$repo/releases/latest/download"
}

$cpu = if ($env:PROCESSOR_ARCHITEW6432) { $env:PROCESSOR_ARCHITEW6432 } else { $env:PROCESSOR_ARCHITECTURE }
$arch = if ($cpu -eq 'ARM64') { 'arm64' } else { 'amd64' }
$asset = "nummo-windows-$arch.zip"

$tmp = Join-Path ([IO.Path]::GetTempPath()) ("nummo-" + [Guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Force -Path $tmp | Out-Null
try {
  $zip = Join-Path $tmp $asset
  Write-Host "Baixando $asset..."
  Invoke-WebRequest -UseBasicParsing -Uri "$baseUrl/$asset" -OutFile $zip

  try {
    $sums = (Invoke-WebRequest -UseBasicParsing -Uri "$baseUrl/checksums.txt").Content
    if ($sums -is [byte[]]) { $sums = [Text.Encoding]::UTF8.GetString($sums) }
    $line = ($sums -split "`n") | Where-Object { $_ -match "\s$([regex]::Escape($asset))\s*$" } | Select-Object -First 1
    if ($line) {
      $expected = ($line -split '\s+')[0].ToLower()
      $actual = (Get-FileHash -Algorithm SHA256 -Path $zip).Hash.ToLower()
      if ($expected -ne $actual) { throw "checksum SHA-256 nao confere para $asset" }
    }
  } catch [System.Net.WebException] {
    Write-Host 'checksums.txt indisponivel; seguindo sem verificar o SHA-256.'
  }

  # Encerra uma instancia aberta para conseguir substituir o executavel (e, de uma instalacao do
  # FinFlow, nome antigo, para liberar a pasta de dados que o Nummo migra na primeira execucao).
  Get-Process -Name nummo, finflow -ErrorAction SilentlyContinue |
    Where-Object {
      $path = $_.Path
      $path -and ($path.StartsWith($installDir, [StringComparison]::OrdinalIgnoreCase) -or
        $path.StartsWith($legacyDir, [StringComparison]::OrdinalIgnoreCase))
    } |
    Stop-Process -Force -ErrorAction SilentlyContinue

  New-Item -ItemType Directory -Force -Path $installDir | Out-Null
  Expand-Archive -Path $zip -DestinationPath $installDir -Force
} finally {
  Remove-Item -Recurse -Force -Path $tmp -ErrorAction SilentlyContinue
}

$exe = Join-Path $installDir 'nummo.exe'
Write-Host "Nummo instalado em $exe ($(& $exe version))"

# finflow.exe de uma instalacao anterior (antes FinFlow) vira uma copia do Nummo, para atalhos e
# configuracoes de MCP que apontam para ele continuarem funcionando com os mesmos dados.
foreach ($old in @((Join-Path $installDir 'finflow.exe'), (Join-Path $legacyDir 'finflow.exe')) | Select-Object -Unique) {
  if (Test-Path $old) {
    Copy-Item -Force -Path $exe -Destination $old
    Write-Host "$old (nome antigo) agora abre o Nummo."
  }
}

if (-not $env:NUMMO_NO_PATH) {
  $userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
  $parts = @($userPath -split ';' | Where-Object { $_ })
  if ($parts -notcontains $installDir) {
    [Environment]::SetEnvironmentVariable('Path', (($parts + $installDir) -join ';'), 'User')
    $env:Path = "$env:Path;$installDir"
    Write-Host "Pasta adicionada ao PATH do usuario (abra um novo terminal para usar 'nummo')."
  }
}

Write-Host ''
Write-Host 'Para comecar: nummo   (abre http://localhost:3333)'
Write-Host 'Com dados de exemplo: nummo serve --seed'
Write-Host "Ou de dois cliques em $exe"
