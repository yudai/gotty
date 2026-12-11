package main

import (
	"io/ioutil"
	"os"
	"testing"

	"github.com/codegangsta/cli"

	"github.com/yudai/gotty/server"
	"github.com/yudai/gotty/utils"
)

func TestApplyImplicitAuthFlagsPreservesConfigFile(t *testing.T) {
	cfgFile, err := ioutil.TempFile("", "gotty-config-test")
	if err != nil {
		t.Fatalf("failed to create temp config file: %v", err)
	}
	defer os.Remove(cfgFile.Name())

	cfgContent := `
enable_basic_auth = true
credential = "user:pass"
enable_tls_client_auth = true
tls_ca_crt_file = "/tmp/ca.crt"
`
	if _, err := cfgFile.WriteString(cfgContent); err != nil {
		t.Fatalf("failed to write temp config file: %v", err)
	}
	if err := cfgFile.Close(); err != nil {
		t.Fatalf("failed to close temp config file: %v", err)
	}

	appOptions := &server.Options{}
	if err := utils.ApplyDefaultValues(appOptions); err != nil {
		t.Fatalf("ApplyDefaultValues failed: %v", err)
	}
	if err := utils.ApplyConfigFile(cfgFile.Name(), appOptions); err != nil {
		t.Fatalf("ApplyConfigFile failed: %v", err)
	}

	cliFlags, flagMappings, err := utils.GenerateFlags(appOptions)
	if err != nil {
		t.Fatalf("GenerateFlags failed: %v", err)
	}

	app := cli.NewApp()
	app.Flags = cliFlags
	app.Action = func(c *cli.Context) {
		utils.ApplyFlags(cliFlags, flagMappings, c, appOptions)
		applyImplicitAuthFlags(c, appOptions)
	}
	if err := app.Run([]string{"gotty"}); err != nil {
		t.Fatalf("app.Run failed: %v", err)
	}

	if !appOptions.EnableBasicAuth {
		t.Errorf("expected EnableBasicAuth to remain true when set in config file")
	}
	if !appOptions.EnableTLSClientAuth {
		t.Errorf("expected EnableTLSClientAuth to remain true when set in config file")
	}
}

func TestApplyImplicitAuthFlagsEnablesFromCLI(t *testing.T) {
	appOptions := &server.Options{}
	if err := utils.ApplyDefaultValues(appOptions); err != nil {
		t.Fatalf("ApplyDefaultValues failed: %v", err)
	}

	cliFlags, flagMappings, err := utils.GenerateFlags(appOptions)
	if err != nil {
		t.Fatalf("GenerateFlags failed: %v", err)
	}

	app := cli.NewApp()
	app.Flags = cliFlags
	app.Action = func(c *cli.Context) {
		utils.ApplyFlags(cliFlags, flagMappings, c, appOptions)
		applyImplicitAuthFlags(c, appOptions)
	}
	if err := app.Run([]string{"gotty", "--credential", "admin:secret", "--tls-ca-crt", "/tmp/ca.crt"}); err != nil {
		t.Fatalf("app.Run failed: %v", err)
	}

	if !appOptions.EnableBasicAuth {
		t.Errorf("expected EnableBasicAuth to be true when --credential is set")
	}
	if !appOptions.EnableTLSClientAuth {
		t.Errorf("expected EnableTLSClientAuth to be true when --tls-ca-crt is set")
	}
}
