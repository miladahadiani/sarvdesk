# Finds out why a browser cannot open the Sarvdesk page while other programs can.
# It sends hello messages of different sizes to the server and changes nothing on this computer.
param([string]$Server = "desk.sarvsepid.ir", [int]$Port = 443)

function U16([int]$n) { [byte[]]@([math]::Floor($n / 256), ($n % 256)) }
function Hex([string]$h) { [byte[]]@(for ($i = 0; $i -lt $h.Length; $i += 2) { [Convert]::ToByte($h.Substring($i, 2), 16) }) }

function Hello([int]$total) {
  $name = [Text.Encoding]::ASCII.GetBytes($Server)
  $ext = [byte[]]((Hex "0000") + (U16 ($name.Length + 5)) + (U16 ($name.Length + 3)) + (Hex "00") + (U16 $name.Length) + $name +
    (Hex "000a00080006001d00170018" ) + (Hex "000b00020100") + (Hex "000d0012001004030804040105030805050108060601") + (Hex "00170000") + (Hex "ff01000100"))
  $head = [byte[]]((Hex "0303") + (New-Object byte[] 32) + (Hex "00000cc02bc02fc02cc030cca9cca80100"))
  $pad = $total - 9 - $head.Length - 2 - $ext.Length - 4
  $body = [byte[]]($head + (U16 ($ext.Length + 4 + $pad)) + $ext + (Hex "0015") + (U16 $pad) + (New-Object byte[] $pad))
  [byte[]]((Hex "160301") + (U16 ($body.Length + 4)) + (Hex "0100") + (U16 $body.Length) + $body)
}

function Ask([string]$what, [int]$size, [int]$cut) {
  $yes = 0
  foreach ($i in 1..2) {
    $c = New-Object Net.Sockets.TcpClient
    try {
      $c.NoDelay = $true
      $c.Connect($Server, $Port)
      $s = $c.GetStream(); $s.ReadTimeout = 6000
      $b = Hello $size
      if ($cut) {
        for ($p = 0; $p -lt $b.Length; $p += $cut) { $s.Write($b, $p, [math]::Min($cut, $b.Length - $p)); $s.Flush(); Start-Sleep -Milliseconds 60 }
      } else { $s.Write($b, 0, $b.Length) }
      if ($s.ReadByte() -eq 22) { $yes++ }
    } catch { } finally { $c.Close() }
  }
  "{0,-34} {1}" -f $what, $(if ($yes -eq 2) { "OK" } elseif ($yes) { "SOMETIMES" } else { "NO ANSWER" })
}

"Server: $Server"
Ask "1  small, one packet" 400 0
Ask "2  medium, one packet" 1200 0
Ask "3  almost full packet" 1440 0
Ask "4  big, like Chrome" 1800 0
Ask "5  big, in small pieces" 1800 600
Ask "6  small, cut in two" 400 200
"Internet address: " + $(try { (New-Object Net.WebClient).DownloadString("https://api.ipify.org") } catch { "unknown" })
