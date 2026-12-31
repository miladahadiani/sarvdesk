# Opens each app in apps\ and saves pictures of its window in pictures\. Only for a throwaway test machine.
$ErrorActionPreference = 'Stop'
# The test machine must not appear in the customers' panel, so the real server is out of reach here,
# and a complete server of our own answers under its name.
Add-Content "$env:windir\System32\drivers\etc\hosts" "`r`n127.0.0.1 desk.sarvsepid.ir"
New-NetFirewallRule -DisplayName 'No Sarvdesk server' -Direction Outbound -Action Block -RemoteAddress 37.152.179.32 | Out-Null
$ErrorActionPreference = 'Continue'
New-Item -ItemType Directory -Force C:\box, C:\out | Out-Null
wsl --import box C:\box box.tar.gz --version 1
Start-Process wsl -ArgumentList "-d box -u root -- /bin/bash /sarvdesk/together.sh /sarvdesk /mnt/c/out" -WindowStyle Hidden `
  -RedirectStandardOutput C:\out\box.log -RedirectStandardError C:\out\box.err
for ($i = 0; $i -lt 60 -and -not (Test-Path C:\out\ready); $i++) { Start-Sleep 2 }
function Logs { foreach ($f in Get-ChildItem C:\out\*.log, C:\out\*.err) { "== $($f.Name)"; Get-Content $f.FullName -Tail 40 } }
if (-not (Test-Path C:\out\ready)) { Logs; throw 'The server did not start.' }
certutil -addstore Root C:\out\root.crt | Out-Null
$ErrorActionPreference = 'Stop'

Add-Type -AssemblyName System.Drawing, System.Windows.Forms
Add-Type @'
using System; using System.Runtime.InteropServices; using System.Text; using System.Collections.Generic;
public class Win {
  public struct Rect { public int L, T, R, B; }
  delegate bool Each(IntPtr h, IntPtr p);
  [DllImport("user32.dll")] static extern bool EnumWindows(Each e, IntPtr p);
  [DllImport("user32.dll")] static extern bool IsWindowVisible(IntPtr h);
  [DllImport("user32.dll")] static extern uint GetWindowThreadProcessId(IntPtr h, out uint pid);
  [DllImport("user32.dll", CharSet = CharSet.Unicode)] static extern int GetWindowText(IntPtr h, StringBuilder s, int n);
  [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr h, out Rect r);
  [DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr h);
  [DllImport("user32.dll")] public static extern bool SetProcessDPIAware();
  [DllImport("user32.dll")] static extern bool SetCursorPos(int x, int y);
  [DllImport("user32.dll")] static extern void mouse_event(uint f, uint x, uint y, uint d, UIntPtr e);
  public static void Click(int x, int y, int times) { SetCursorPos(x, y); System.Threading.Thread.Sleep(300);
    for (int i = 0; i < times; i++) { mouse_event(2, 0, 0, 0, UIntPtr.Zero); mouse_event(4, 0, 0, 0, UIntPtr.Zero); System.Threading.Thread.Sleep(80); } }
  [DllImport("user32.dll")] public static extern bool SetWindowPos(IntPtr h, IntPtr a, int x, int y, int w, int t, uint f);
  public static string Title(IntPtr h) { var s = new StringBuilder(200); GetWindowText(h, s, 200); return s.ToString(); }
  public static List<IntPtr> Of(HashSet<uint> pids) {
    var l = new List<IntPtr>();
    EnumWindows((h, p) => { uint q; GetWindowThreadProcessId(h, out q); Rect r; GetWindowRect(h, out r);
      if (IsWindowVisible(h) && pids.Contains(q) && r.R - r.L > 150 && r.B - r.T > 150) l.Add(h); return true; }, IntPtr.Zero);
    return l;
  }
}
'@
[Win]::SetProcessDPIAware() | Out-Null
New-Item -ItemType Directory -Force pictures | Out-Null

function Save($rect, $file) {
  $b = New-Object System.Drawing.Bitmap $rect.Width, $rect.Height
  [System.Drawing.Graphics]::FromImage($b).CopyFromScreen($rect.X, $rect.Y, 0, 0, $b.Size)
  $b.Save((Join-Path (Resolve-Path pictures) $file)); $b.Dispose()
}

# The apps have this built in. Written here too, the test also runs with apps from before that.
$https = "[options]`nallow-websocket = 'Y'`n"
$missing = @()
foreach ($app in 'Sarvdesk', 'SarvdeskUnattended', 'SarvdeskTechnician') {
  $exe = (Get-ChildItem "apps\$app-1*.exe").FullName
  foreach ($look in @('en', 'light'), @('fa', 'light'), @('en', 'dark'), @('fr', 'light')) {
    if ($look[0] -eq 'fr' -and $app -ne 'SarvdeskTechnician') { continue }
    $config = "$env:APPDATA\$app\config"
    New-Item -ItemType Directory -Force $config | Out-Null
    [IO.File]::WriteAllText("$config\${app}_local.toml", "[options]`nlang = '$($look[0])'`ntheme = '$($look[1])'`n")
    [IO.File]::WriteAllText("$config\${app}2.toml", $https)
    $before = (Get-Process).Id
    Start-Process $exe
    $windows = @()
    for ($i = 0; $i -lt 45 -and -not $windows; $i++) {
      Start-Sleep 2
      $new = New-Object 'System.Collections.Generic.HashSet[uint32]'
      Get-Process | Where-Object { $_.Id -notin $before -and $_.ProcessName -like 'Sarvdesk*' } | ForEach-Object { [void]$new.Add([uint32]$_.Id) }
      $windows = @([Win]::Of($new))
    }
    Start-Sleep 14
    $windows = @([Win]::Of($new))
    $name = "$app-$($look -join '-')"
    Save ([System.Windows.Forms.Screen]::PrimaryScreen.Bounds) "$name-screen.png"
    if (-not $windows) { $missing += $name }
    $n = 0
    foreach ($w in $windows) {
      [Win]::SetWindowPos($w, [IntPtr]::Zero, 20, 20, 0, 0, 1) | Out-Null
      [Win]::SetForegroundWindow($w) | Out-Null
      Start-Sleep 2
      $r = New-Object Win+Rect; [Win]::GetWindowRect($w, [ref]$r) | Out-Null
      "$name window $n '$([Win]::Title($w))' $($r.R - $r.L)x$($r.B - $r.T)"
      Save (New-Object System.Drawing.Rectangle $r.L, $r.T, ($r.R - $r.L), ($r.B - $r.T)) "$name-$n.png"; $n++
    }
    Get-Process | Where-Object { $_.ProcessName -like 'Sarvdesk*' } | Stop-Process -Force -ErrorAction SilentlyContinue
    Start-Sleep 3
  }
}
# A technician connects to an unattended computer. Both are this machine, so they get different IDs.
function Config($app, $text, $local) {
  $config = "$env:APPDATA\$app\config"
  Remove-Item "$env:APPDATA\$app" -Recurse -Force -ErrorAction SilentlyContinue
  New-Item -ItemType Directory -Force $config | Out-Null
  [IO.File]::WriteAllText("$config\$app.toml", $text)
  [IO.File]::WriteAllText("$config\${app}2.toml", $https)
  [IO.File]::WriteAllText("$config\${app}_local.toml", "[options]`nlang = 'en'`ntheme = 'light'`n$local")
}
$screen = [System.Windows.Forms.Screen]::PrimaryScreen.Bounds
$login = Get-Content C:\out\login.json -Raw | ConvertFrom-Json
Config 'SarvdeskUnattended' "id = '900000002'`npassword = 'Together-2026'`n" ''
Config 'SarvdeskTechnician' "id = '900000001'`n" ("access_token = '$($login.access_token)'`nuser_info = '" + ($login.user | ConvertTo-Json -Compress) + "'`n")
# The apps trust only the real server, whose private key stays there. For this test the unpacked copies
# get the public key of the server beside them, or they would rightly refuse the session.
$real = (Get-Content sarvdesk\servers\production.json -Raw | ConvertFrom-Json).key
$key = (Get-Content C:\out\key -Raw).Trim()
if ($key.Length -ne $real.Length) { throw 'The keys have different lengths.' }
function Keyed($app) {
  $folder = "$env:LOCALAPPDATA\$($app.ToLower())"
  $bytes = [Text.Encoding]::GetEncoding(28591)
  $changed = 0
  foreach ($f in Get-ChildItem $folder -Recurse -File -Include *.dll, *.exe) {
    $text = $bytes.GetString([IO.File]::ReadAllBytes($f.FullName))
    if ($text.Contains($real)) { [IO.File]::WriteAllBytes($f.FullName, $bytes.GetBytes($text.Replace($real, $key))); $changed++ }
  }
  if (-not $changed) { throw "$app holds no server key." }
  "$folder\$app.exe"
}
Start-Process (Keyed 'SarvdeskUnattended')
Start-Sleep 30
Save $screen 'session-1.png'
Start-Process (Keyed 'SarvdeskTechnician') -ArgumentList '--connect', '900000002', '--password', 'Together-2026'
foreach ($n in 2..5) { Start-Sleep 10; Save $screen "session-$n.png" }

# The same with the Support app: the technician types the one-time password, and only then the customer sees Accept.
Get-Process | Where-Object { $_.ProcessName -like 'Sarvdesk*' } | Stop-Process -Force -ErrorAction SilentlyContinue
Start-Sleep 3
function Windows($app) {
  $ids = New-Object 'System.Collections.Generic.HashSet[uint32]'
  Get-Process $app -ErrorAction SilentlyContinue | ForEach-Object { [void]$ids.Add([uint32]$_.Id) }
  foreach ($w in [Win]::Of($ids)) {
    $r = New-Object Win+Rect; [Win]::GetWindowRect($w, [ref]$r) | Out-Null
    [pscustomobject]@{ Handle = $w; X = $r.L; Y = $r.T; Width = $r.R - $r.L; Height = $r.B - $r.T; Title = [Win]::Title($w) }
  }
}
Config 'Sarvdesk' "id = '900000003'`n" ''
Start-Process (Keyed 'Sarvdesk')
Start-Sleep 30
$support = @(Windows 'Sarvdesk')[0]
[Win]::SetWindowPos($support.Handle, [IntPtr]::Zero, 20, 60, 0, 0, 1) | Out-Null
[Win]::SetForegroundWindow($support.Handle) | Out-Null
Start-Sleep 2
# A double click on the one-time password copies it.
[Win]::Click(20 + [int]($support.Width * 0.2), 60 + [int]($support.Height * 0.59), 2)
Start-Sleep 1
$password = [System.Windows.Forms.Clipboard]::GetText()
"The one-time password has $($password.Length) characters."
Save $screen 'support-1.png'
Start-Process "$env:LOCALAPPDATA\sarvdesktechnician\SarvdeskTechnician.exe" -ArgumentList '--connect', '900000003'
# Longer than the Accept window's program waits without a request.
Start-Sleep 25
Windows 'Sarvdesk' | Format-Table | Out-String
Windows 'SarvdeskTechnician' | Format-Table | Out-String
if (@(Windows 'Sarvdesk').Count -gt 1) { $missing += 'Support: Accept appeared before the password' }
Save $screen 'support-2.png'
$w = @(Windows 'SarvdeskTechnician')[0]
[Win]::SetForegroundWindow($w.Handle) | Out-Null
Start-Sleep 1
[System.Windows.Forms.SendKeys]::SendWait("$password{ENTER}")
Start-Sleep 10
Windows 'Sarvdesk' | Format-Table | Out-String
Save $screen 'support-3.png'
$ask = @(Windows 'Sarvdesk' | Where-Object { $_.Handle -ne $support.Handle })[0]
if (-not $ask) { $missing += 'Support: Accept after the password' }
else {
  Save (New-Object System.Drawing.Rectangle $ask.X, $ask.Y, $ask.Width, $ask.Height) 'support-accept.png'
  # The first green button from the bottom is Accept, or it is above the one that also gives more rights.
  $b = New-Object System.Drawing.Bitmap $ask.Width, $ask.Height
  [System.Drawing.Graphics]::FromImage($b).CopyFromScreen($ask.X, $ask.Y, 0, 0, $b.Size)
  $spot = $null
  for ($y = $ask.Height - 8; $y -gt $ask.Height / 2 -and -not $spot; $y -= 2) {
    $c = $b.GetPixel([int]($ask.Width * 0.15), $y)
    if ($c.G -gt $c.R + 40 -and $c.G -gt $c.B + 10) { $spot = $y }
  }
  "Accept is at $spot of $($ask.Height)."
  if ($spot) { [Win]::Click($ask.X + [int]($ask.Width * 0.15), $ask.Y + $spot - 8, 1) }
  Start-Sleep 12
  Save $screen 'support-4.png'
}

# The Support app shares its one-time password with an open ticket, until it is closed. The Unattended app never does.
Get-Process | Where-Object { $_.ProcessName -like 'Sarvdesk*' } | Stop-Process -Force -ErrorAction SilentlyContinue
Start-Sleep 3
$api = 'https://desk.sarvsepid.ir/api'
function Ask($id) {
  $body = @{ id = $id; name = 'Test'; contact = '0912'; message = "Printer $id" } | ConvertTo-Json
  (Invoke-RestMethod "$api/help" -Method Post -ContentType 'application/json' -Body $body).data.token
}
function Shown($id) {
  $list = (Invoke-RestMethod "$api/admin/messages" -Headers @{ 'api-token' = $login.access_token }).data.list
  @($list | Where-Object { $_.device -eq $id })[0].password
}
Config 'Sarvdesk' "id = '900000003'`n" "sarvdesk-help-tokens = '$(Ask '900000003')'`n"
Config 'SarvdeskUnattended' "id = '900000002'`npassword = 'Together-2026'`n" "sarvdesk-help-tokens = '$(Ask '900000002')'`n"
Start-Process "$env:LOCALAPPDATA\sarvdesk\Sarvdesk.exe"
Start-Process "$env:LOCALAPPDATA\sarvdeskunattended\SarvdeskUnattended.exe"
Start-Sleep 40
$n = 0
foreach ($w in @(Windows 'Sarvdesk') + @(Windows 'SarvdeskUnattended')) {
  [Win]::SetWindowPos($w.Handle, [IntPtr]::Zero, 10 + 420 * $n, 10, 0, 0, 1) | Out-Null
  [Win]::SetForegroundWindow($w.Handle) | Out-Null; $n++; Start-Sleep 1
}
Save $screen 'ticket.png'
"The panel shows '$(Shown '900000003')' for Support and '$(Shown '900000002')' for Unattended."
if (-not (Shown '900000003')) { $missing += 'Support: the password with the ticket' }
if (Shown '900000002') { $missing += 'Unattended: its password must stay there' }
Get-Process | Where-Object { $_.ProcessName -like 'Sarvdesk*' } | Stop-Process -Force -ErrorAction SilentlyContinue
Start-Sleep 40
if (Shown '900000003') { $missing += 'Support: the password must go when the app is closed' }
'The password is gone after closing the app.'
Logs
foreach ($app in 'Sarvdesk', 'SarvdeskUnattended', 'SarvdeskTechnician') {
  Get-ChildItem "$env:APPDATA\$app\log" -Recurse -File -Filter *.log | ForEach-Object { "== $app $($_.Directory.Name)"; Get-Content $_.FullName -Tail 60 }
}

# Also in the log, for places that cannot download the pictures.
foreach ($f in Get-ChildItem pictures\*.png -Exclude *-screen.png) {
  $t = [Convert]::ToBase64String([IO.File]::ReadAllBytes($f.FullName))
  for ($i = 0; $i -lt $t.Length; $i += 4000) { "PIC $($f.BaseName) $($t.Substring($i, [Math]::Min(4000, $t.Length - $i)))" }
}
if ($missing) { throw "No window appeared for: $($missing -join ', ')" }
