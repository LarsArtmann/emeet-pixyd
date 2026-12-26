//go:build linux

package pixy

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	errorfamily "github.com/larsartmann/go-error-family"
	"github.com/larsartmann/go-error-family/errorfamilytest"
)

func TestDefaultState(t *testing.T) {
	t.Parallel()

	s := DefaultState()

	if s.Camera != DesiredPrivacy {
		t.Errorf("DefaultState().Camera = %v, want %v", s.Camera, StatePrivacy)
	}

	if s.Audio != AudioNC {
		t.Errorf("DefaultState().Audio = %v, want %v", s.Audio, AudioNC)
	}

	if s.Gesture {
		t.Error("DefaultState().Gesture = true, want false")
	}

	if s.InCall {
		t.Error("DefaultState().InCall = true, want false")
	}

	if s.AutoMode != AutoFull {
		t.Errorf("DefaultState().AutoMode = %q, want %q", s.AutoMode, AutoFull)
	}
}

func TestDefaultConfig(t *testing.T) {
	t.Parallel()

	c := DefaultConfig()

	if c.StateDir != DefaultStateDir {
		t.Errorf("DefaultConfig().StateDir = %v, want %v", c.StateDir, DefaultStateDir)
	}

	if c.PollInterval != DefaultPollInterval {
		t.Errorf("DefaultConfig().PollInterval = %v, want %v", c.PollInterval, DefaultPollInterval)
	}

	if c.DebounceCount != DefaultDebounceCount {
		t.Errorf(
			"DefaultConfig().DebounceCount = %v, want %v",
			c.DebounceCount,
			DefaultDebounceCount,
		)
	}

	if c.WebAddr != DefaultWebAddr {
		t.Errorf("DefaultConfig().WebAddr = %v, want %v", c.WebAddr, DefaultWebAddr)
	}
}

func TestConfig_SocketPath(t *testing.T) {
	t.Parallel()

	c := Config{StateDir: testStateDir}

	want := testStateDir + "/control.sock"
	if got := c.SocketPath(); got != want {
		t.Errorf("Config.SocketPath() = %v, want %v", got, want)
	}
}

func TestSetDeadline(t *testing.T) {
	t.Parallel()

	server, client := net.Pipe()

	t.Cleanup(func() {
		_ = server.Close()
		_ = client.Close()
	})

	err := SetDeadline(client, 100*time.Millisecond)
	if err != nil {
		t.Fatalf("SetDeadline() unexpected error: %v", err)
	}
}

func TestSendCommand_DialFailure(t *testing.T) {
	t.Parallel()

	_, err := SendCommand(context.Background(), "/tmp/nonexistent-socket-path-test.sock", "status")
	if err == nil {
		t.Fatal("SendCommand() expected error for nonexistent socket, got nil")
	}
}

func TestSendCommand_EndToEnd(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	socketPath := tmpDir + "/test.sock"

	var lc net.ListenConfig

	listener, err := lc.Listen(context.Background(), "unix", socketPath)
	if err != nil {
		t.Fatalf("failed to listen: %v", err)
	}

	t.Cleanup(func() { _ = listener.Close() })

	go func() {
		conn, acceptErr := listener.Accept()
		if acceptErr != nil {
			return
		}
		defer func() { _ = conn.Close() }()

		buf := make([]byte, SocketBufSize)

		n, readErr := conn.Read(buf)
		if readErr != nil {
			return
		}

		_, _ = conn.Write([]byte("response:" + string(buf[:n])))
	}()

	got, err := SendCommand(context.Background(), socketPath, "hello")
	if err != nil {
		t.Fatalf("SendCommand() unexpected error: %v", err)
	}

	if got != "response:hello" {
		t.Errorf("SendCommand() = %q, want %q", got, "response:hello")
	}
}

func TestConfigValidate(t *testing.T) {
	t.Parallel()

	valid := Config{
		StateDir:      testStateDir,
		PollInterval:  time.Second,
		DebounceCount: 3,
		WebAddr:       "127.0.0.1:8090",
		AutoMode:      AutoFull,
		DefaultAudio:  AudioNC,
	}

	t.Run("valid default config", func(t *testing.T) {
		t.Parallel()

		err := DefaultConfig().Validate()
		if err != nil {
			t.Fatalf("DefaultConfig().Validate() = %v", err)
		}
	})

	t.Run("valid custom config", func(t *testing.T) {
		t.Parallel()

		err := valid.Validate()
		if err != nil {
			t.Fatalf("Validate() = %v", err)
		}
	})

	tests := []struct {
		name   string
		mutate func(*Config)
		want   error
	}{
		{"empty state dir", func(c *Config) { c.StateDir = "" }, ErrStateDirEmpty},
		{"zero poll interval", func(c *Config) { c.PollInterval = 0 }, ErrPollIntervalZero},
		{"negative poll interval", func(c *Config) { c.PollInterval = -1 }, ErrPollIntervalZero},
		{"zero debounce", func(c *Config) { c.DebounceCount = 0 }, ErrDebounceCountZero},
		{"negative debounce", func(c *Config) { c.DebounceCount = -1 }, ErrDebounceCountZero},
		{"empty web addr", func(c *Config) { c.WebAddr = "" }, ErrWebAddrEmpty},
		{
			"invalid auto mode",
			func(c *Config) { c.AutoMode = AutoMode("bogus") },
			ErrInvalidAutoMode,
		},
		{
			"invalid default audio",
			func(c *Config) { c.DefaultAudio = AudioMode("bogus") },
			ErrInvalidDefaultAudio,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			cfg := valid
			tc.mutate(&cfg)

			err := cfg.Validate()
			if !errors.Is(err, tc.want) {
				t.Errorf("Validate() = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestConfigValidate_MultipleInvalidFields(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		mutate   func(*Config)
		wants    []error
		messages []string
	}{
		{
			"three invalid fields",
			func(c *Config) {
				c.StateDir = ""
				c.PollInterval = -1
				c.WebAddr = ""
			},
			[]error{ErrStateDirEmpty, ErrPollIntervalZero, ErrWebAddrEmpty},
			[]string{"state directory", "poll interval", "web address"},
		},
		{
			"two invalid fields",
			func(c *Config) {
				c.DebounceCount = 0
				c.AutoMode = AutoMode("bogus")
			},
			[]error{ErrDebounceCountZero, ErrInvalidAutoMode},
			[]string{"debounce count", "config auto mode \"bogus\""},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			cfg := DefaultConfig()
			tc.mutate(&cfg)

			err := cfg.Validate()
			if err == nil {
				t.Fatal("Validate() = nil, want joined field errors")
			}

			for _, want := range tc.wants {
				if !errors.Is(err, want) {
					t.Errorf("Validate() = %v, want errors.Is match for %v", err, want)
				}
			}

			for _, msg := range tc.messages {
				if !strings.Contains(err.Error(), msg) {
					t.Errorf("Validate() message %q does not name the field: %q", err.Error(), msg)
				}
			}
		})
	}
}

func TestConfigValidate_ClassificationUnchangedByCompose(t *testing.T) {
	t.Parallel()

	cfg := DefaultConfig()
	cfg.WebAddr = ""

	single := ErrWebAddrEmpty

	composed := cfg.Validate()
	if composed == nil {
		t.Fatal("Validate() = nil, want ErrWebAddrEmpty")
	}

	errorfamilytest.AssertFamily(t, composed, errorfamily.Classify(single))
	errorfamilytest.AssertExitCode(t, composed, errorfamily.ExitCode(single))
	errorfamilytest.AssertCode(t, composed, errorfamily.Code(single))
}

func TestConfigFromEnv_DefaultsWhenUnset(t *testing.T) {
	// Serial on purpose: the state directory also reads XDG_RUNTIME_DIR, which
	// a CI runner sets while /run/emeet-pixyd is absent there, so the session
	// fallback would replace the documented default unless the variable is
	// emptied (t.Setenv is unavailable in a parallel test).
	t.Setenv("XDG_RUNTIME_DIR", "")

	cfg := ConfigFromEnv()
	def := DefaultConfig()

	// Config carries a []int64 slice, so it is not comparable with ==.
	if !reflect.DeepEqual(cfg, def) {
		t.Errorf("ConfigFromEnv() with no env vars = %+v, want %+v", cfg, def)
	}
}

// TestConfigFromEnv_StateDirResolution pins the order in which the state
// directory is picked. The daemon and a CLI started from a plain shell must
// agree on the socket path without either side exporting a variable: on the
// NixOS module the provisioned /run/emeet-pixyd wins, on any other
// distribution the session's runtime directory does (the packaged user unit
// and the documented one point the daemon at the same place).
func TestConfigFromEnv_StateDirResolution(t *testing.T) {
	t.Parallel()

	const session = "/run/user/1000"

	tests := []struct {
		name        string
		env         map[string]string
		provisioned bool
		want        string
	}{
		{
			name:        "an explicit variable wins over a provisioned system directory",
			env:         map[string]string{"EMEET_PIXYD_STATE_DIR": "/custom", "XDG_RUNTIME_DIR": session},
			provisioned: true,
			want:        "/custom",
		},
		{
			name:        "a provisioned system directory wins over the session one",
			env:         map[string]string{"XDG_RUNTIME_DIR": session},
			provisioned: true,
			want:        DefaultStateDir,
		},
		{
			name: "an unprovisioned host falls back to the session runtime directory",
			env:  map[string]string{"XDG_RUNTIME_DIR": session},
			want: session + "/emeet-pixyd",
		},
		{
			name: "without a session the documented default stays",
			env:  map[string]string{"XDG_RUNTIME_DIR": ""},
			want: DefaultStateDir,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			getenv := func(key string) string { return tc.env[key] }
			provisioned := func() bool { return tc.provisioned }

			cfg := configFromEnv(getenv, provisioned)

			if cfg.StateDir != tc.want {
				t.Errorf("StateDir = %q, want %q (env %v, system directory provisioned: %v)",
					cfg.StateDir, tc.want, tc.env, tc.provisioned)
			}
		})
	}
}

func TestIsDir(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	file := filepath.Join(dir, "file")

	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatalf("create %s: %v", file, err)
	}

	if !isDir(dir) {
		t.Errorf("isDir(%q) = false, want true for a directory", dir)
	}

	if isDir(file) {
		t.Errorf("isDir(%q) = true, want false for a regular file", file)
	}

	if missing := filepath.Join(dir, "missing"); isDir(missing) {
		t.Errorf("isDir(%q) = true, want false for a path that does not exist", missing)
	}
}

func TestConfigFromEnv_OverridesFromEnv(t *testing.T) {
	t.Setenv("EMEET_PIXYD_STATE_DIR", "/tmp/custom-state")
	t.Setenv("EMEET_PIXYD_WEB_ADDR", "0.0.0.0:9999")
	t.Setenv("EMEET_PIXYD_POLL_INTERVAL", "5s")
	t.Setenv("EMEET_PIXYD_DEBOUNCE_COUNT", "7")
	t.Setenv("EMEET_PIXYD_DEBUG", "true")

	cfg := ConfigFromEnv()

	if cfg.StateDir != "/tmp/custom-state" {
		t.Errorf("StateDir = %q, want %q", cfg.StateDir, "/tmp/custom-state")
	}

	if cfg.WebAddr != "0.0.0.0:9999" {
		t.Errorf("WebAddr = %q, want %q", cfg.WebAddr, "0.0.0.0:9999")
	}

	if cfg.PollInterval != 5*time.Second {
		t.Errorf("PollInterval = %v, want %v", cfg.PollInterval, 5*time.Second)
	}

	if cfg.DebounceCount != 7 {
		t.Errorf("DebounceCount = %d, want 7", cfg.DebounceCount)
	}

	if !cfg.Debug {
		t.Error("Debug = false, want true")
	}
}

func TestConfigFromEnv_DebugAcceptsOne(t *testing.T) {
	t.Setenv("EMEET_PIXYD_DEBUG", "1")

	cfg := ConfigFromEnv()

	if !cfg.Debug {
		t.Error("Debug = false, want true for '1'")
	}
}

func TestConfigFromEnv_UpdateCheckDefaultOn(t *testing.T) {
	t.Parallel()

	if !DefaultConfig().UpdateCheck {
		t.Error("DefaultConfig().UpdateCheck = false, want true")
	}

	if !ConfigFromEnv().UpdateCheck {
		t.Error("ConfigFromEnv().UpdateCheck = false, want true when env unset")
	}
}

func TestConfigFromEnv_UpdateCheckOptOut(t *testing.T) {
	t.Setenv("EMEET_PIXYD_UPDATE_CHECK", "off")

	if ConfigFromEnv().UpdateCheck {
		t.Error("UpdateCheck = true for 'off', want false")
	}

	t.Setenv("EMEET_PIXYD_UPDATE_CHECK", "OFF")

	if ConfigFromEnv().UpdateCheck {
		t.Error("UpdateCheck = true for 'OFF', want false")
	}

	t.Setenv("EMEET_PIXYD_UPDATE_CHECK", "Disabled")

	if ConfigFromEnv().UpdateCheck {
		t.Error("UpdateCheck = true for 'Disabled', want false")
	}
}

func TestConfigFromEnv_UpdateCheckExplicitOn(t *testing.T) {
	t.Setenv("EMEET_PIXYD_UPDATE_CHECK", "on")

	if !ConfigFromEnv().UpdateCheck {
		t.Error("UpdateCheck = false for 'on', want true")
	}

	t.Setenv("EMEET_PIXYD_UPDATE_CHECK", "true")

	if !ConfigFromEnv().UpdateCheck {
		t.Error("UpdateCheck = false for 'true', want true")
	}

	t.Setenv("EMEET_PIXYD_UPDATE_CHECK", "1")

	if !ConfigFromEnv().UpdateCheck {
		t.Error("UpdateCheck = false for '1', want true")
	}
}

func TestConfigFromEnv_UpdateCheckInvalidKeepsDefault(t *testing.T) {
	t.Setenv("EMEET_PIXYD_UPDATE_CHECK", "maybe")

	if !ConfigFromEnv().UpdateCheck {
		t.Error("UpdateCheck = false for invalid 'maybe', want default true")
	}
}

func TestConfigFromEnv_FirmwareCheckDefaultOff(t *testing.T) {
	t.Parallel()

	if DefaultConfig().FirmwareCheck {
		t.Error("DefaultConfig().FirmwareCheck = true, want the default off")
	}

	if ConfigFromEnv().FirmwareCheck {
		t.Error("FirmwareCheck = true when env unset, want the default off")
	}
}

func TestConfigFromEnv_FirmwareCheckOptIn(t *testing.T) {
	t.Setenv("EMEET_PIXYD_FIRMWARE_CHECK", "on")

	if !ConfigFromEnv().FirmwareCheck {
		t.Error("FirmwareCheck = false for 'on', want true")
	}

	t.Setenv("EMEET_PIXYD_FIRMWARE_CHECK", "TRUE")

	if !ConfigFromEnv().FirmwareCheck {
		t.Error("FirmwareCheck = false for 'TRUE', want true")
	}
}

func TestConfigFromEnv_FirmwareCheckOptOut(t *testing.T) {
	t.Setenv("EMEET_PIXYD_FIRMWARE_CHECK", "off")

	if ConfigFromEnv().FirmwareCheck {
		t.Error("FirmwareCheck = true for 'off', want false")
	}

	t.Setenv("EMEET_PIXYD_FIRMWARE_CHECK", "0")

	if ConfigFromEnv().FirmwareCheck {
		t.Error("FirmwareCheck = true for '0', want false")
	}
}

func TestConfigFromEnv_FirmwareCheckInvalidKeepsDefault(t *testing.T) {
	t.Setenv("EMEET_PIXYD_FIRMWARE_CHECK", "maybe")

	if ConfigFromEnv().FirmwareCheck {
		t.Error("FirmwareCheck = true for invalid 'maybe', want default false")
	}
}

func TestParseBool(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		input   string
		want    bool
		wantErr bool
	}{
		{input: "on", want: true},
		{input: "true", want: true},
		{input: "1", want: true},
		{input: "enabled", want: true},
		{input: " off ", want: false},
		{input: "false", want: false},
		{input: "0", want: false},
		{input: "disabled", want: false},
		{input: "maybe", wantErr: true},
		{input: "", wantErr: true},
	} {
		got, err := ParseBool(tc.input)

		if tc.wantErr {
			if err == nil {
				t.Errorf("ParseBool(%q): expected error, got nil", tc.input)
			}

			continue
		}

		if err != nil {
			t.Errorf("ParseBool(%q): unexpected error: %v", tc.input, err)

			continue
		}

		if got != tc.want {
			t.Errorf("ParseBool(%q) = %v, want %v", tc.input, got, tc.want)
		}
	}
}

func TestConfigFromEnv_IgnoresInvalidValues(t *testing.T) {
	t.Setenv("EMEET_PIXYD_POLL_INTERVAL", "not-a-duration")
	t.Setenv("EMEET_PIXYD_DEBOUNCE_COUNT", "not-a-number")

	cfg := ConfigFromEnv()
	def := DefaultConfig()

	if cfg.PollInterval != def.PollInterval {
		t.Errorf(
			"PollInterval = %v, want default %v (invalid env ignored)",
			cfg.PollInterval, def.PollInterval,
		)
	}

	if cfg.DebounceCount != def.DebounceCount {
		t.Errorf(
			"DebounceCount = %d, want default %d (invalid env ignored)",
			cfg.DebounceCount, def.DebounceCount,
		)
	}
}

func TestConfigFromEnv_PartialOverride(t *testing.T) {
	t.Setenv("EMEET_PIXYD_STATE_DIR", "/custom")

	cfg := ConfigFromEnv()

	if cfg.StateDir != "/custom" {
		t.Errorf("StateDir = %q, want %q", cfg.StateDir, "/custom")
	}

	if cfg.WebAddr != DefaultWebAddr {
		t.Errorf("WebAddr = %q, want default %q", cfg.WebAddr, DefaultWebAddr)
	}
}

func TestDefaultConfig_NewFields(t *testing.T) {
	t.Parallel()

	c := DefaultConfig()

	if c.AutoMode != AutoFull {
		t.Errorf("DefaultConfig().AutoMode = %q, want %q", c.AutoMode, AutoFull)
	}

	if c.DefaultAudio != AudioNC {
		t.Errorf("DefaultConfig().DefaultAudio = %q, want %q", c.DefaultAudio, AudioNC)
	}
}

func TestDefaultConfig_DoesNotDriftFromDefaultState(t *testing.T) {
	t.Parallel()

	cfg := DefaultConfig()
	state := DefaultState()

	if cfg.AutoMode != state.AutoMode {
		t.Errorf(
			"DefaultConfig().AutoMode (%q) != DefaultState().AutoMode (%q): defaults drifted",
			cfg.AutoMode, state.AutoMode,
		)
	}

	if cfg.DefaultAudio != state.Audio {
		t.Errorf(
			"DefaultConfig().DefaultAudio (%q) != DefaultState().Audio (%q): defaults drifted",
			cfg.DefaultAudio, state.Audio,
		)
	}
}

func TestConfigFromEnv_AutoAndAudio(t *testing.T) {
	t.Setenv("EMEET_PIXYD_AUTO", "false")
	t.Setenv("EMEET_PIXYD_DEFAULT_AUDIO", "live")

	cfg := ConfigFromEnv()

	if cfg.AutoMode != AutoOff {
		t.Errorf("AutoMode = %q, want %q", cfg.AutoMode, AutoOff)
	}

	if cfg.DefaultAudio != AudioLive {
		t.Errorf("DefaultAudio = %q, want %q", cfg.DefaultAudio, AudioLive)
	}
}

func TestConfigFromEnv_InvalidAudioIgnored(t *testing.T) {
	t.Setenv("EMEET_PIXYD_DEFAULT_AUDIO", "invalid")

	cfg := ConfigFromEnv()

	if cfg.DefaultAudio != AudioNC {
		t.Errorf("DefaultAudio = %q, want default %q", cfg.DefaultAudio, AudioNC)
	}
}

func TestParseExtraProductIDs(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		value string
		want  []USBProductID
	}{
		{"empty", "", nil},
		{"whitespace only", "  ,  ", nil},
		{"single 0x form", "0x0119", []USBProductID{0x0119}},
		{"single bare hex", "01ab", []USBProductID{0x01ab}},
		{"uppercase 0X", "0X003F", []USBProductID{0x003f}},
		{"multiple with spaces", "0x0119, 01ab ,003f", []USBProductID{0x0119, 0x01ab, 0x003f}},
		{"invalid entries skipped", "0x0119,nope,,zz", []USBProductID{0x0119}},
		{"non-positive entries skipped", "0, -1, 0x0119", []USBProductID{0x0119}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := ParseExtraProductIDs(tc.value)
			if !slices.Equal(got, tc.want) {
				t.Errorf("ParseExtraProductIDs(%q) = %v, want %v", tc.value, got, tc.want)
			}
		})
	}
}

func TestConfigFromEnv_ExtraProductIDs(t *testing.T) {
	t.Setenv("EMEET_PIXYD_EXTRA_PRODUCT_IDS", "0x0119,01ab")

	cfg := ConfigFromEnv()

	want := []USBProductID{0x0119, 0x01ab}
	if !slices.Equal(cfg.ExtraProductIDs, want) {
		t.Errorf("ExtraProductIDs = %v, want %v", cfg.ExtraProductIDs, want)
	}
}

func TestParseUSBProductID(t *testing.T) {
	t.Parallel()

	if got, err := ParseUSBProductID("0x0119"); err != nil || got != 0x0119 {
		t.Errorf("ParseUSBProductID(0x-prefix) = %v, %v; want %v, nil", got, err, USBProductID(0x0119))
	}

	if got, err := ParseUSBProductID("  01AB "); err != nil || got != 0x01ab {
		t.Errorf("ParseUSBProductID(bare-hex+spaces) = %v, %v; want %v, nil", got, err, USBProductID(0x01ab))
	}

	for _, bad := range []string{"", "nope", "0", "-1", "zz"} {
		if _, err := ParseUSBProductID(bad); !errors.Is(err, ErrInvalidProductID) {
			t.Errorf("ParseUSBProductID(%q) error = %v, want ErrInvalidProductID", bad, err)
		}
	}
}
