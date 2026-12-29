# Installs the latest cc-statusline release on Windows.
# Set $env:INSTALL_DIR to change the location, default is %LOCALAPPDATA%\Programs\cc-statusline

# wrapped in a script block so nothing leaks into the caller's session
& {
    $ErrorActionPreference = 'Stop'
    $ProgressPreference = 'SilentlyContinue' # the progress bar makes downloads slow
    [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12

    $name = 'cc-statusline'
    $url = "https://github.com/MuhamedUsman/$name/releases/latest/download"
    $dir = if ($env:INSTALL_DIR) { $env:INSTALL_DIR } else { Join-Path $env:LOCALAPPDATA "Programs\$name" }

    # PROCESSOR_ARCHITEW6432 is the real architecture when running in 32-bit PowerShell
    $cpu = if ($env:PROCESSOR_ARCHITEW6432) { $env:PROCESSOR_ARCHITEW6432 } else { $env:PROCESSOR_ARCHITECTURE }
    $arch = switch ($cpu) {
        'AMD64' { 'x86_64' }
        'ARM64' { 'arm64' }
        'x86' { 'i386' }
        default { throw "unsupported architecture: $cpu" }
    }

    $archive = "${name}_Windows_$arch.zip"
    $tmp = Join-Path ([IO.Path]::GetTempPath()) ([Guid]::NewGuid())
    New-Item -ItemType Directory $tmp | Out-Null
    try {
        Write-Host "Downloading $archive"
        Invoke-WebRequest -UseBasicParsing "$url/$archive" -OutFile "$tmp\$archive"
        Invoke-WebRequest -UseBasicParsing "$url/checksums.txt" -OutFile "$tmp\checksums.txt"

        $want = Get-Content "$tmp\checksums.txt" | ForEach-Object {
            $hash, $file = $_ -split '\s+', 2
            if ($file -eq $archive) { $hash }
        }
        if (-not $want) { throw "no checksum found for $archive" }
        if ($want -ne (Get-FileHash "$tmp\$archive" -Algorithm SHA256).Hash) { throw "checksum mismatch for $archive" }

        Expand-Archive "$tmp\$archive" "$tmp\out"
        New-Item -ItemType Directory -Force $dir | Out-Null
        Copy-Item -Force "$tmp\out\$name.exe" "$dir\$name.exe"
    }
    finally {
        Remove-Item -Recurse -Force $tmp
    }

    # forward slashes need no escaping in JSON
    $command = "$dir\$name.exe" -replace '\\', '/'
    Write-Host @"
Installed to $dir\$name.exe

Add this to ~/.claude/settings.json:

  "statusLine": {
    "type": "command",
    "command": "$command",
    "refreshInterval": 10
  }
"@
}
