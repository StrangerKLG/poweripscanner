//go:build linux

package tray

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/StrangerKLG/poweripscanner/internal/webui"
	"github.com/godbus/dbus/v5"
)

const (
	serviceName = "org.kde.StatusNotifierItem.PIPS"
	objectPath  = dbus.ObjectPath("/StatusNotifierItem")
)

type item struct {
	url    string
	opener func(string) error
}

func (i *item) Activate(_, _ int32) *dbus.Error {
	if err := i.opener(i.url); err != nil {
		return dbus.MakeFailedError(err)
	}
	return nil
}
func (i *item) SecondaryActivate(_, _ int32) *dbus.Error { return i.Activate(0, 0) }
func (i *item) ContextMenu(_, _ int32) *dbus.Error       { return i.Activate(0, 0) }
func (i *item) Scroll(_ int32, _ string) *dbus.Error     { return nil }

type properties struct{ iconPath string }

type iconPixmap struct {
	Width  int32
	Height int32
	Bytes  []byte
}

func (p *properties) Get(iface, property string) (dbus.Variant, *dbus.Error) {
	if iface != "org.kde.StatusNotifierItem" {
		return dbus.Variant{}, dbus.MakeFailedError(fmt.Errorf("unknown interface %s", iface))
	}
	values := p.values()
	value, ok := values[property]
	if !ok {
		return dbus.Variant{}, dbus.MakeFailedError(fmt.Errorf("unknown property %s", property))
	}
	return dbus.MakeVariant(value), nil
}
func (p *properties) GetAll(iface string) (map[string]dbus.Variant, *dbus.Error) {
	if iface != "org.kde.StatusNotifierItem" {
		return nil, dbus.MakeFailedError(fmt.Errorf("unknown interface %s", iface))
	}
	out := map[string]dbus.Variant{}
	for key, value := range p.values() {
		out[key] = dbus.MakeVariant(value)
	}
	return out, nil
}
func (p *properties) Set(_, _ string, _ dbus.Variant) *dbus.Error {
	return dbus.MakeFailedError(fmt.Errorf("properties are read-only"))
}
func (p *properties) values() map[string]any {
	return map[string]any{"Category": "ApplicationStatus", "Id": "pips", "Title": "PowerIPScanner", "Status": "Active", "WindowId": uint32(0), "IconName": "pips", "IconThemePath": p.iconPath, "ToolTip": struct {
		IconName           string
		IconPixmap         []iconPixmap
		Title, Description string
	}{"pips", []iconPixmap{}, "PowerIPScanner", "Network scanner is running"}, "ItemIsMenu": false}
}

func Run(url string) error {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return fmt.Errorf("connect session D-Bus: %w", err)
	}
	defer conn.Close()
	reply, err := conn.RequestName(serviceName, dbus.NameFlagDoNotQueue)
	if err != nil {
		return err
	}
	if reply != dbus.RequestNameReplyPrimaryOwner {
		return fmt.Errorf("another PIPS tray instance is already running")
	}
	iconPath, err := installIcon()
	if err != nil {
		return err
	}
	if err := conn.Export(&item{url: url, opener: openBrowser}, objectPath, "org.kde.StatusNotifierItem"); err != nil {
		return err
	}
	if err := conn.Export(&properties{iconPath: iconPath}, objectPath, "org.freedesktop.DBus.Properties"); err != nil {
		return err
	}
	watcher := conn.Object("org.kde.StatusNotifierWatcher", "/StatusNotifierWatcher")
	if call := watcher.Call("org.kde.StatusNotifierWatcher.RegisterStatusNotifierItem", 0, serviceName); call.Err != nil {
		return fmt.Errorf("register tray icon: %w", call.Err)
	}
	select {}
}

func installIcon() (string, error) {
	directory := filepath.Join(os.TempDir(), "pips-icon-theme")
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return "", err
	}
	data, err := webui.Asset("icon.svg")
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(directory, "pips.svg"), data, 0o644); err != nil {
		return "", err
	}
	return directory, nil
}

func openBrowser(url string) error { return exec.Command("xdg-open", url).Start() }
