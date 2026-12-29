<#
.SYNOPSIS
Registers shortcuts to the executables built by scripts/build.sh in the current user's SendTo folder.
.DESCRIPTION
Run without arguments to register or update all shortcuts.
Use -App to select specific apps, -List to check registration status,
-Remove to remove managed shortcuts, and -WhatIf to preview changes.
.EXAMPLE
./scripts/sendto.ps1 -WhatIf
.EXAMPLE
./scripts/sendto.ps1 -App wt,vscode,zed
.EXAMPLE
./scripts/sendto.ps1 -List
.EXAMPLE
./scripts/sendto.ps1 -Remove -App wt
#>
[CmdletBinding(SupportsShouldProcess, DefaultParameterSetName = 'Register', PositionalBinding = $false)]
param(
    [ValidateNotNullOrEmpty()]
    [string[]]$App,

    [Parameter(ParameterSetName = 'List')]
    [switch]$List,

    [Parameter(ParameterSetName = 'Remove')]
    [switch]$Remove
)

$ErrorActionPreference = 'Stop'
$sumatra = 'C:\Program Files\SumatraPDF\SumatraPDF.exe'
$apps = @(
    @{ Name = 'zed'; Icon = "$env:LOCALAPPDATA\Programs\Zed\bin\Zed.exe" }
    @{ Name = 'vscode'; Icon = 'C:\Program Files\Microsoft VS Code\Code.exe' }
    @{ Name = 'insiders'; Icon = 'C:\Program Files\Microsoft VS Code Insiders\Code - Insiders.exe' }
    @{ Name = 'paint'; Package = 'Microsoft.Paint'; Icon = 'PaintApp\mspaint.exe' }
    @{ Name = 'wt'; Package = 'Microsoft.WindowsTerminal'; Icon = 'WindowsTerminal.exe' }
    @{ Name = '2_sumatra'; Icon = $sumatra }
    @{ Name = '3_sumatra'; Icon = $sumatra }
    @{
        Name = 'unpack'
        Icon = 'C:\Program Files\7-Zip\7zFM.exe'
        Arguments = '--pause-on-error'
    }
)

if ($App) {
    # Also accept a comma-separated argument from powershell.exe -File.
    $App = $App -split ','
    foreach ($name in $App) {
        if ($name -notin $apps.Name) {
            throw "Unknown app '$name'. Available apps: $($apps.Name -join ', ')"
        }
    }
    $apps = $apps | Where-Object { $_.Name -in $App }
}

function Get-IconLocation($Item) {
    $path = $Item.Icon
    if ($Item['Package']) {
        # App execution aliases do not contain the application's icon.
        try {
            $package = Get-AppxPackage -Name $Item.Package
            $path = Join-Path $package.InstallLocation $path
        } catch {
            return ',0'
        }
    }
    if ([IO.File]::Exists($path)) {
        return "$path,0"
    }
    return ',0'
}

$sendTo = [Environment]::GetFolderPath([Environment+SpecialFolder]::SendTo)
if (-not [IO.Directory]::Exists($sendTo)) {
    throw 'Cannot access the current user''s SendTo folder.'
}
$dist = Join-Path (Split-Path -Parent $PSScriptRoot) 'dist'
$shell = New-Object -ComObject WScript.Shell
$failed = $false

foreach ($item in $apps) {
    $name = $item.Name
    $path = Join-Path $sendTo "$name.lnk"
    $target = Join-Path $dist "$name.exe"
    $description = "windows-go-tools/$name"
    $arguments = [string]$item['Arguments']

    try {
        $exists = Test-Path -LiteralPath $path
        $link = $null
        if ($exists) {
            $file = Get-Item -LiteralPath $path -Force
            if (-not $file.PSIsContainer -and -not ($file.Attributes -band [IO.FileAttributes]::ReparsePoint)) {
                $link = $shell.CreateShortcut($path)
            }
        }
        $conflict = $exists -and ($null -eq $link -or $link.Description -cne $description)

        if ($conflict -and -not $List) {
            Write-Warning "Skipping unmanaged shortcut: $path"
            continue
        }
        if ($Remove) {
            if ($exists -and $PSCmdlet.ShouldProcess($path, 'Remove shortcut')) {
                Remove-Item -LiteralPath $path -Confirm:$false
                Write-Output "Removed: $path"
            }
            continue
        }
        $targetExists = [IO.File]::Exists($target)
        $currentTarget = if ($null -ne $link) { $link.TargetPath }
        $icon = Get-IconLocation $item
        $upToDate = $currentTarget -eq $target -and $link.Arguments -ceq $arguments -and
            $link.WorkingDirectory -eq '' -and $link.IconLocation -eq $icon

        if ($List) {
            $status = if (-not $exists) { 'Not registered' }
                      elseif ($conflict) { 'Conflict' }
                      elseif (-not $targetExists) { 'Missing target' }
                      elseif (-not $upToDate) { 'Needs update' }
                      else { 'Registered' }
            [pscustomobject]@{ App = $name; Status = $status; TargetPath = $currentTarget }
            continue
        }
        if (-not $targetExists) {
            throw "Executable not found: $target"
        }
        if ($upToDate) {
            Write-Output "Unchanged: $path"
            continue
        }
        $action = if ($exists) { 'Update' } else { 'Create' }
        if ($PSCmdlet.ShouldProcess($path, "$action shortcut to $target")) {
            if (-not $exists) {
                $link = $shell.CreateShortcut($path)
            }
            $link.TargetPath = $target
            $link.Arguments = $arguments
            $link.WorkingDirectory = ''
            $link.IconLocation = $icon
            $link.Description = $description
            $link.Save()
            Write-Output "${action}d: $path"
        }
    } catch {
        $failed = $true
        Write-Error "${name}: $_" -ErrorAction Continue
    }
}
exit [int]$failed
