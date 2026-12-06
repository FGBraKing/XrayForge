package main

import (
	"context"
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"

	"XrayForge/internal/app"
	"XrayForge/internal/storage"
	"XrayForge/internal/tui"
	"XrayForge/internal/xray"
)

func main() {
	store, err := openStore()
	if err != nil {
		fmt.Fprintf(os.Stderr, "xrayforge: %v\n", err)
		os.Exit(1)
	}
	configs := app.NewConfigService(store)

	var session *app.Session
	if len(os.Args) > 1 {
		session, err = configs.ImportPath(os.Args[1])
		if err != nil {
			fmt.Fprintf(os.Stderr, "导入失败：%v\n", err)
			os.Exit(1)
		}
	}

	var root *tui.App
	if session == nil {
		root = tui.NewEmptyApp()
	} else {
		root = tui.NewApp(session)
		binary := os.Getenv("XRAYFORGE_XRAY_BINARY")
		runner := xray.NewRunner(binary)
		detected := ""
		if probe := xray.Probe(context.Background(), binary); probe.State == xray.StateReady {
			detected = probe.Version.String()
			runner.AssetDir = os.Getenv("XRAYFORGE_XRAY_ASSET_DIR")
			runner.CertDir = os.Getenv("XRAYFORGE_XRAY_CERT_DIR")
		}
		session.SetNativeChecker(app.NewNativeAdapter(runner), detected)
	}
	root.SetSaveFunc(func(s *app.Session) error {
		return configs.Save(s)
	})

	p := tea.NewProgram(root)
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "xrayforge: %v\n", err)
		os.Exit(1)
	}
}

func openStore() (*storage.ConfigStore, error) {
	dir, err := storage.DataDir()
	if err != nil {
		return nil, err
	}
	layout := storage.NewLayout(dir)
	if err := layout.Ensure(); err != nil {
		return nil, err
	}
	return storage.NewConfigStore(layout), nil
}
