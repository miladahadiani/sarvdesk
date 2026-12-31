# Opens each app in apps\ and saves pictures of its window in pictures\. Only for a throwaway test machine.
$ErrorActionPreference = 'Stop'
# The test machine must not appear in the customers' panel, so the real server is out of reach here.
Add-Content "$env:windir\System32\drivers\etc\hosts" "`r`n127.0.0.1 desk.sarvsepid.ir"
New-NetFirewallRule -DisplayName 'No Sarvdesk server' -Direction Outbound -Action Block -RemoteAddress 37.152.179.32 | Out-Null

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

$missing = @()
foreach ($app in 'Sarvdesk', 'SarvdeskUnattended', 'SarvdeskTechnician') {
  $exe = (Get-ChildItem "apps\$app-1*.exe").FullName
  foreach ($look in @('en', 'light'), @('fa', 'light'), @('en', 'dark')) {
    $config = "$env:APPDATA\$app\config"
    New-Item -ItemType Directory -Force $config | Out-Null
    [IO.File]::WriteAllText("$config\${app}_local.toml", "[options]`nlang = '$($look[0])'`ntheme = '$($look[1])'`n")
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
# Also in the log, for places that cannot download the pictures.
foreach ($f in Get-ChildItem pictures\*.png -Exclude *-screen.png) {
  $t = [Convert]::ToBase64String([IO.File]::ReadAllBytes($f.FullName))
  for ($i = 0; $i -lt $t.Length; $i += 4000) { "PIC $($f.BaseName) $($t.Substring($i, [Math]::Min(4000, $t.Length - $i)))" }
}
if ($missing) { throw "No window appeared for: $($missing -join ', ')" }
