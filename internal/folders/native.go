package folders

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"unicode/utf16"
)

var ErrNoDialog = errors.New("no folder dialog is available")

const dialogTitle = "Choose a Git repository"

// It returns "" when the person cancels.
func Pick(ctx context.Context, start string) (string, error) {
	wsl := os.Getenv("WSL_DISTRO_NAME")
	switch {
	case runtime.GOOS == "windows":
		return pickWindows(ctx, "powershell.exe", start)
	case wsl != "":
		path, err := pickWindows(ctx, "/mnt/c/Windows/System32/WindowsPowerShell/v1.0/powershell.exe", ToWindows(start, wsl))
		return Normalize(path), err
	case runtime.GOOS == "darwin":
		return pickWith(ctx, "osascript",
			"-e", "on run argv",
			"-e", "POSIX path of (choose folder with prompt (item 1 of argv) default location (POSIX file (item 2 of argv)))",
			"-e", "end run", dialogTitle, start)
	}
	if _, err := exec.LookPath("zenity"); err == nil {
		return pickWith(ctx, "zenity", "--file-selection", "--directory", "--title="+dialogTitle, "--filename="+start+"/")
	}
	if _, err := exec.LookPath("kdialog"); err == nil {
		return pickWith(ctx, "kdialog", "--title", dialogTitle, "--getexistingdirectory", start)
	}
	return "", ErrNoDialog
}

func ToWindows(path, distro string) string {
	if rest, ok := strings.CutPrefix(path, "/mnt/"); ok && len(rest) > 1 && rest[1] == '/' {
		return strings.ToUpper(rest[:1]) + `:\` + strings.ReplaceAll(rest[2:], "/", `\`)
	}
	return `\\wsl.localhost\` + distro + strings.ReplaceAll(path, "/", `\`)
}

func pickWith(ctx context.Context, name string, args ...string) (string, error) {
	var out, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdout, cmd.Stderr = &out, &stderr
	err := cmd.Run()
	var exit *exec.ExitError
	if errors.As(err, &exit) && ctx.Err() == nil {
		// Exit code 1 means Cancel. osascript also uses it for real errors.
		if exit.ExitCode() == 1 && (name != "osascript" || strings.Contains(stderr.String(), "-128")) {
			return "", nil
		}
		return "", fmt.Errorf("folder dialog: %s", strings.TrimSpace(stderr.String()))
	}
	if err != nil {
		return "", err
	}
	path := strings.TrimRight(out.String(), "\r\n")
	if len(path) > 1 {
		path = strings.TrimSuffix(path, "/")
	}
	return path, nil
}

// windowsScript opens the Explorer-style dialog. FolderBrowserDialog in Windows
// PowerShell only offers the old tree view. Paths travel as Base64, so quotes
// and code pages cannot change them.
const windowsScript = `
$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
Add-Type -AssemblyName System.Windows.Forms
Add-Type -TypeDefinition @'
using System;
using System.Runtime.InteropServices;
public static class FolderDialog {
  [ComImport, Guid("DC1C5A9C-E88A-4DDE-A5A1-60F82A20AEF7")] class Dialog {}
  [ComImport, Guid("42F85136-DB7E-439C-85F1-E4075D135FC8"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
  interface IFileDialog {
    [PreserveSig] int Show(IntPtr owner);
    void SetFileTypes(uint n, IntPtr types);
    void SetFileTypeIndex(uint i);
    void GetFileTypeIndex(out uint i);
    void Advise(IntPtr events, out uint cookie);
    void Unadvise(uint cookie);
    void SetOptions(uint options);
    void GetOptions(out uint options);
    void SetDefaultFolder(IShellItem item);
    void SetFolder(IShellItem item);
    void GetFolder(out IShellItem item);
    void GetCurrentSelection(out IShellItem item);
    void SetFileName([MarshalAs(UnmanagedType.LPWStr)] string name);
    void GetFileName(out IntPtr name);
    void SetTitle([MarshalAs(UnmanagedType.LPWStr)] string title);
    void SetOkButtonLabel([MarshalAs(UnmanagedType.LPWStr)] string text);
    void SetFileNameLabel([MarshalAs(UnmanagedType.LPWStr)] string text);
    void GetResult(out IShellItem item);
  }
  [ComImport, Guid("43826D1E-E718-42EE-BC55-A1E261C37BFE"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
  interface IShellItem {
    void BindToHandler(IntPtr ctx, ref Guid handler, ref Guid iid, out IntPtr result);
    void GetParent(out IShellItem item);
    void GetDisplayName(uint kind, [MarshalAs(UnmanagedType.LPWStr)] out string name);
  }
  [DllImport("shell32.dll", CharSet = CharSet.Unicode, PreserveSig = false)]
  static extern void SHCreateItemFromParsingName(string path, IntPtr ctx, ref Guid iid, out IShellItem item);

  public static string Pick(IntPtr owner, string title, string start) {
    var dialog = (IFileDialog)new Dialog();
    uint options;
    dialog.GetOptions(out options);
    dialog.SetOptions(options | 0x20 | 0x40); // folders only, real paths only
    dialog.SetTitle(title);
    IShellItem item;
    try {
      var iid = typeof(IShellItem).GUID;
      SHCreateItemFromParsingName(start, IntPtr.Zero, ref iid, out item);
      dialog.SetFolder(item);
    } catch (Exception) {} // Windows chooses a folder when start cannot be opened
    int result = dialog.Show(owner);
    if (result == unchecked((int)0x800704C7)) return ""; // cancelled
    Marshal.ThrowExceptionForHR(result);
    dialog.GetResult(out item);
    string path;
    item.GetDisplayName(0x80058000, out path);
    return path;
  }
}
'@
$start = [Text.Encoding]::UTF8.GetString([Convert]::FromBase64String('START'))
# A topmost owner keeps the dialog in front of the browser.
$owner = New-Object Windows.Forms.Form -Property @{ TopMost = $true; ShowInTaskbar = $false; Opacity = 0; StartPosition = 'CenterScreen' }
$owner.Show()
$owner.Activate()
try { $path = [FolderDialog]::Pick($owner.Handle, 'TITLE', $start) } finally { $owner.Dispose() }
[Console]::Out.Write([Convert]::ToBase64String([Text.Encoding]::UTF8.GetBytes($path)))
`

func pickWindows(ctx context.Context, powershell, start string) (string, error) {
	return runPowerShell(ctx, powershell, strings.NewReplacer(
		"START", base64.StdEncoding.EncodeToString([]byte(start)), "TITLE", dialogTitle).Replace(windowsScript))
}

func runPowerShell(ctx context.Context, powershell, script string) (string, error) {
	if _, err := exec.LookPath(powershell); err != nil {
		return "", ErrNoDialog
	}
	var buf bytes.Buffer
	binary.Write(&buf, binary.LittleEndian, utf16.Encode([]rune(script)))
	var out, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, powershell, "-NoProfile", "-NonInteractive", "-STA",
		"-EncodedCommand", base64.StdEncoding.EncodeToString(buf.Bytes()))
	cmd.Stdout, cmd.Stderr = &out, &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("folder dialog: %w: %.300s", err, stderr.String())
	}
	path, err := base64.StdEncoding.DecodeString(strings.TrimSpace(out.String()))
	return string(path), err
}
