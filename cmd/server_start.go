// SPDX-License-Identifier: MIT

package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/otfabric/go-mms"

	"github.com/otfabric/iec61850ctl/pkg/errs"

	"github.com/otfabric/iec61850ctl/pkg/stack/server"

	"github.com/spf13/cobra"
)

var (
	serverStartSCL             string
	serverStartValues          string
	serverStartHost            string
	serverStartPort            int
	serverStartMaxConn         int
	serverStartReadyJSON       bool
	serverStartFixtureID       string
	serverStartFilesDir        string
	serverStartAllowROFC       bool
	serverStartInstanceDomains bool
)

var serverStartCmd = &cobra.Command{
	Use:   "start",
	Short: "Start IEC 61850 MMS server from SCL file",
	Long:  `Load an SCL/CID/ICD file and start the MMS server. Optionally seed leaf values from serialized IED JSON.`,
	RunE:  runServerStart,
}

func init() {
	serverCmd.AddCommand(serverStartCmd)
	serverStartCmd.Flags().StringVar(&serverStartSCL, "scl", "", "path to SCL/CID/ICD file (required)")
	serverStartCmd.Flags().StringVar(&serverStartValues, "values", "", "path to serialized IED JSON (leaf values applied before start)")
	serverStartCmd.Flags().StringVar(&serverStartHost, "host", "0.0.0.0", "bind address")
	serverStartCmd.Flags().IntVarP(&serverStartPort, "port", "p", 102, "MMS port (0 = ephemeral; the bound address is printed and included in --ready-json)")
	serverStartCmd.Flags().IntVar(&serverStartMaxConn, "max-connections", 5, "MMS connections served at once, at most 65535; a connection beyond it is closed at once (0 or less = 5)")
	serverStartCmd.Flags().BoolVar(&serverStartReadyJSON, "ready-json", false, "emit one JSON readiness event on stdout after bind")
	serverStartCmd.Flags().StringVar(&serverStartFixtureID, "fixture-id", "", "optional fixture identifier included in readiness JSON")
	serverStartCmd.Flags().StringVar(&serverStartFilesDir, "files-dir", "", "directory served read-only over MMS file services (list files / get file)")
	serverStartCmd.Flags().BoolVar(&serverStartInstanceDomains, "instance-domain-names", false, "name each MMS domain by its LDevice@inst alone (InteropLD), as iec61850ctl before v0.9.0, instead of the IEC 61850-8-1 name (ldName, else IED name + inst: InteropIEDInteropLD)")
	serverStartCmd.Flags().BoolVar(&serverStartAllowROFC, "allow-readonly-fc-writes", false, "accept client writes to status and measured values (FC ST, MX, SG, SR, OR, EX); simulators and test fixtures only, IEC 61850-7-2 makes them read-only")
	_ = serverStartCmd.MarkFlagRequired("scl")
}

func runServerStart(cmd *cobra.Command, args []string) error {
	if _, err := os.Stat(serverStartSCL); err != nil {
		return fmt.Errorf("SCL file: %w", err)
	}
	if serverStartPort < 0 || serverStartPort > 65535 {
		return errs.Invalidf("--port %d out of range 0..65535 (0 = ephemeral)", serverStartPort)
	}
	if serverStartMaxConn > mms.MaxAssociationsLimit {
		return errs.Invalidf("--max-connections %d out of range 1..%d (0 or less = 5)", serverStartMaxConn, mms.MaxAssociationsLimit)
	}

	ver := strings.TrimSpace(buildMeta.commit)
	if ver == "" {
		ver = strings.TrimSpace(buildMeta.version)
	}
	if ver == "" {
		ver = "dev"
	}

	cfg := server.RunConfig{
		SclPath:               serverStartSCL,
		IEDName:               getIEDName(),
		ValuesPath:            serverStartValues,
		Host:                  serverStartHost,
		Port:                  serverStartPort,
		MaxConnections:        serverStartMaxConn,
		ReadyJSON:             serverStartReadyJSON,
		FixtureID:             serverStartFixtureID,
		Version:               ver,
		FilesDir:              serverStartFilesDir,
		AllowReadOnlyFCWrites: serverStartAllowROFC,
		InstanceDomainNames:   serverStartInstanceDomains,
		Logger:                cmdLogger(),
		Stdout:                cmd.OutOrStdout(),
		Stderr:                cmd.ErrOrStderr(),
	}

	// Cancelling the command context (SIGINT/SIGTERM) shuts the server down cleanly.
	return server.RunContext(cmd.Context(), cfg)
}
