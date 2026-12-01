# Run only after the R156 authority and dispatch explicitly release this action.
# Invoke from the project root. This script writes no receipt or output file.
$ErrorActionPreference = 'Stop'
function Get-PacketSha256([string]$Path) {
    $sha = [System.Security.Cryptography.SHA256]::Create()
    $stream = [System.IO.File]::OpenRead((Resolve-Path -LiteralPath $Path).ProviderPath)
    try { return ([System.BitConverter]::ToString($sha.ComputeHash($stream))).Replace('-', '').ToLowerInvariant() }
    finally { $stream.Dispose(); $sha.Dispose() }
}
$packet = 'docs/work_orders/CCMAI_RUNTIME_156_PORTABLE_PROFILE14_COMPATIBILITY.md'
$runner = '../.Controlled-Vibe-Framework-CVF/scripts/lib/downstream_governance/cvf_downstream_gate_runner.py'
if (-not (Test-Path -LiteralPath '.cvf/manifest.json' -PathType Leaf) -or
    -not (Test-Path -LiteralPath $packet -PathType Leaf) -or
    -not (Test-Path -LiteralPath $runner -PathType Leaf)) {
    [Console]::Error.WriteLine('Required project, packet, or trusted Core runner is missing; invoke from the project root.')
    exit 3
}
try {
    $python = (Get-Command python -CommandType Application -ErrorAction Stop | Select-Object -First 1).Source
    $before = Get-PacketSha256 $packet
    [Console]::Out.WriteLine("PACKET: $packet")
    [Console]::Out.WriteLine("PACKET_SHA256_BEFORE: $before")
    $info = [System.Diagnostics.ProcessStartInfo]::new()
    $info.FileName = $python
    $info.Arguments = '-B ../.Controlled-Vibe-Framework-CVF/scripts/lib/downstream_governance/cvf_downstream_gate_runner.py run --trusted --phase pre-dispatch --project-root . --packet docs/work_orders/CCMAI_RUNTIME_156_PORTABLE_PROFILE14_COMPATIBILITY.md --json'
    $info.WorkingDirectory = (Get-Location).ProviderPath
    $info.UseShellExecute = $false
    $info.RedirectStandardOutput = $true
    $info.RedirectStandardError = $true
    $process = [System.Diagnostics.Process]::new()
    $process.StartInfo = $info
    if (-not $process.Start()) { throw 'Failed to start the trusted runner.' }
    $stdoutTask = $process.StandardOutput.ReadToEndAsync()
    $stderrTask = $process.StandardError.ReadToEndAsync()
    $process.WaitForExit()
    $stdout = $stdoutTask.GetAwaiter().GetResult()
    $stderr = $stderrTask.GetAwaiter().GetResult()
    $code = $process.ExitCode
    [Console]::Out.WriteLine('RUNNER_STDOUT_BEGIN')
    [Console]::Out.Write($stdout)
    if ($stdout.Length -gt 0 -and -not $stdout.EndsWith("`n")) { [Console]::Out.WriteLine() }
    [Console]::Out.WriteLine('RUNNER_STDOUT_END')
    [Console]::Out.WriteLine('RUNNER_STDERR_BEGIN')
    [Console]::Out.Write($stderr)
    if ($stderr.Length -gt 0 -and -not $stderr.EndsWith("`n")) { [Console]::Out.WriteLine() }
    [Console]::Out.WriteLine('RUNNER_STDERR_END')
    [Console]::Out.WriteLine("RUNNER_EXIT_CODE: $code")
    $after = Get-PacketSha256 $packet
    [Console]::Out.WriteLine("PACKET_SHA256_AFTER: $after")
    if ($before -ne $after) {
        [Console]::Error.WriteLine('Packet bytes changed during invocation; result is not bound to stable bytes.')
        exit 3
    }
    exit $code
} catch {
    [Console]::Error.WriteLine("INVOCATION_ERROR: $($_.Exception.Message)")
    exit 3
} finally {
    if ($null -ne $process) { $process.Dispose() }
}
