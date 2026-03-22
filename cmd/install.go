package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/spf13/cobra"
)

var installBrowser string

var installCmd = &cobra.Command{
	Use:   "install",
	Short: "Register native messaging host for browser(s)",
	Long:  "Creates the native messaging host manifest files so the browser can find and launch this binary.",
	RunE:  runInstall,
}

var uninstallCmd = &cobra.Command{
	Use:   "uninstall",
	Short: "Deregister native messaging host",
	RunE:  runUninstall,
}

func init() {
	installCmd.Flags().StringVarP(&installBrowser, "browser", "b", "all", "chrome, firefox, or all")
	uninstallCmd.Flags().StringVarP(&installBrowser, "browser", "b", "all", "chrome, firefox, or all")
	rootCmd.AddCommand(installCmd)
	rootCmd.AddCommand(uninstallCmd)
}

const nativeHostName = "com.s3nik.export_tab_urls"

// chromeManifest is the Chrome/Chromium native messaging host manifest.
type nativeManifest struct {
	Name           string   `json:"name"`
	Description    string   `json:"description"`
	Path           string   `json:"path"`
	Type           string   `json:"type"`
	AllowedOrigins []string `json:"allowed_origins,omitempty"` // Chrome
	AllowedExtensions []string `json:"allowed_extensions,omitempty"` // Firefox
}

func runInstall(cmd *cobra.Command, args []string) error {
	binaryPath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("finding executable path: %w", err)
	}
	// Resolve symlinks to get the real path.
	binaryPath, err = filepath.EvalSymlinks(binaryPath)
	if err != nil {
		return fmt.Errorf("resolving executable path: %w", err)
	}

	if installBrowser == "all" || installBrowser == "chrome" {
		if err := installChrome(binaryPath); err != nil {
			return err
		}
	}
	if installBrowser == "all" || installBrowser == "firefox" {
		if err := installFirefox(binaryPath); err != nil {
			return err
		}
	}

	return nil
}

func runUninstall(cmd *cobra.Command, args []string) error {
	if installBrowser == "all" || installBrowser == "chrome" {
		path := chromeManifestPath()
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("removing chrome manifest: %w", err)
		}
		fmt.Fprintf(os.Stderr, "removed %s\n", path)
	}
	if installBrowser == "all" || installBrowser == "firefox" {
		path := firefoxManifestPath()
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("removing firefox manifest: %w", err)
		}
		fmt.Fprintf(os.Stderr, "removed %s\n", path)
	}
	return nil
}

func installChrome(binaryPath string) error {
	manifest := nativeManifest{
		Name:        nativeHostName,
		Description: "Export Tab URLs native messaging host",
		Path:        binaryPath + " serve",
		Type:        "stdio",
		AllowedOrigins: []string{
			// The extension ID will be known after first install.
			// For development, allow all Chrome extensions.
			"chrome-extension://*/*",
		},
	}
	// Correct: path should be just the binary, serve is handled by the manifest's path
	manifest.Path = binaryPath

	path := chromeManifestPath()
	if err := writeManifest(path, manifest); err != nil {
		return fmt.Errorf("writing chrome manifest: %w", err)
	}
	fmt.Fprintf(os.Stderr, "installed chrome native messaging host at %s\n", path)
	return nil
}

func installFirefox(binaryPath string) error {
	manifest := nativeManifest{
		Name:        nativeHostName,
		Description: "Export Tab URLs native messaging host",
		Path:        binaryPath,
		Type:        "stdio",
		AllowedExtensions: []string{
			"export-tab-urls@s3nik",
		},
	}

	path := firefoxManifestPath()
	if err := writeManifest(path, manifest); err != nil {
		return fmt.Errorf("writing firefox manifest: %w", err)
	}
	fmt.Fprintf(os.Stderr, "installed firefox native messaging host at %s\n", path)
	return nil
}

func writeManifest(path string, manifest nativeManifest) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}

func chromeManifestPath() string {
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "darwin":
		return filepath.Join(home, "Library", "Application Support", "Google", "Chrome",
			"NativeMessagingHosts", nativeHostName+".json")
	case "linux":
		return filepath.Join(home, ".config", "google-chrome",
			"NativeMessagingHosts", nativeHostName+".json")
	case "windows":
		// Windows uses registry, but the manifest file goes here:
		return filepath.Join(home, "AppData", "Local", "Google", "Chrome",
			"User Data", "NativeMessagingHosts", nativeHostName+".json")
	default:
		return ""
	}
}

func firefoxManifestPath() string {
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "darwin":
		return filepath.Join(home, "Library", "Application Support", "Mozilla",
			"NativeMessagingHosts", nativeHostName+".json")
	case "linux":
		return filepath.Join(home, ".mozilla", "native-messaging-hosts", nativeHostName+".json")
	case "windows":
		return filepath.Join(home, "AppData", "Roaming", "Mozilla",
			"NativeMessagingHosts", nativeHostName+".json")
	default:
		return ""
	}
}
