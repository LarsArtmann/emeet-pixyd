package pixy_test

import (
	"time"

	pixy "github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The environment variables ConfigFromEnv recognizes; the BeforeEach empties
// every one so a spec never inherits the developer's shell.
const (
	envStateDir      = "EMEET_PIXYD_STATE_DIR"
	envWebAddr       = "EMEET_PIXYD_WEB_ADDR"
	envPollInterval  = "EMEET_PIXYD_POLL_INTERVAL"
	envDebounceCount = "EMEET_PIXYD_DEBOUNCE_COUNT"
	envDebug         = "EMEET_PIXYD_DEBUG"
	envAuto          = "EMEET_PIXYD_AUTO"
	envDefaultAudio  = "EMEET_PIXYD_DEFAULT_AUDIO"
	envExtraIDs      = "EMEET_PIXYD_EXTRA_PRODUCT_IDS"
	envUpdateCheck   = "EMEET_PIXYD_UPDATE_CHECK"
	envFirmwareCheck = "EMEET_PIXYD_FIRMWARE_CHECK"
)

// envSessionRuntimeDir is not a daemon setting, but the state directory
// falls back to it when /run/emeet-pixyd is not provisioned, so a spec must
// empty it as well to see the documented default (a CI runner sets it while
// the system directory is absent there).
const envSessionRuntimeDir = "XDG_RUNTIME_DIR"

// Input values and expectations shared by the table entries below.
const (
	customStateDir     = "/tmp/emeet-pixyd-spec-state"
	customWebAddr      = "127.0.0.1:9099"
	customPollInterval = 7 * time.Second
	customDebounce     = 5
	notPositive        = 0
)

// envNames lists every variable ConfigFromEnv reads, for wholesale clearing.
var envNames = []string{
	envStateDir,
	envWebAddr,
	envPollInterval,
	envDebounceCount,
	envDebug,
	envAuto,
	envDefaultAudio,
	envExtraIDs,
	envUpdateCheck,
	envFirmwareCheck,
	envSessionRuntimeDir,
}

// withEnv sets one environment variable for the rest of the spec and restores
// the previous value when the spec ends. It relies on the serial suite: Go's
// Setenv panics in a test that called t.Parallel.
func withEnv(name, value string) {
	GinkgoT().Setenv(name, value)
}

// configWith returns the default configuration with exactly one field overridden.
func configWith(override func(*pixy.Config)) pixy.Config {
	cfg := pixy.DefaultConfig()

	override(&cfg)

	return cfg
}

var _ = Describe("Configuration from the environment", func() {
	BeforeEach(func() {
		// An empty value behaves like an unset one in ConfigFromEnv, so
		// emptying every variable isolates a spec from the surrounding shell.
		for _, name := range envNames {
			withEnv(name, "")
		}
	})

	Context("when no variable carries a value", func() {
		It("keeps every field at its default", func() {
			Expect(pixy.ConfigFromEnv()).To(Equal(pixy.DefaultConfig()))
		})
	})

	Context("when one variable carries a valid value", func() {
		DescribeTable(
			"overrides exactly its own field and leaves every other field at its default",
			func(name, value string, override func(*pixy.Config)) {
				withEnv(name, value)

				Expect(pixy.ConfigFromEnv()).To(Equal(configWith(override)))
			},
			Entry("the state directory sets the state directory", envStateDir, customStateDir,
				func(cfg *pixy.Config) { cfg.StateDir = customStateDir },
			),
			Entry("the web address sets the web address", envWebAddr, customWebAddr,
				func(cfg *pixy.Config) { cfg.WebAddr = customWebAddr },
			),
			Entry("the poll interval sets the poll interval", envPollInterval, "7s",
				func(cfg *pixy.Config) { cfg.PollInterval = customPollInterval },
			),
			Entry("the debounce count sets the debounce count", envDebounceCount, "5",
				func(cfg *pixy.Config) { cfg.DebounceCount = customDebounce },
			),
			Entry("the debug flag turns debugging on", envDebug, "true",
				func(cfg *pixy.Config) { cfg.Debug = true },
			),
			Entry("the auto strategy sets the auto strategy", envAuto, "tracking-only",
				func(cfg *pixy.Config) { cfg.AutoMode = pixy.AutoTrackingOnly },
			),
			Entry("the default audio mode sets the default audio", envDefaultAudio, "live",
				func(cfg *pixy.Config) { cfg.DefaultAudio = pixy.AudioLive },
			),
			Entry("the extra product ids set the extra product ids", envExtraIDs, "0x00c0,0x0118",
				func(cfg *pixy.Config) {
					cfg.ExtraProductIDs = []pixy.USBProductID{pixy.ProductIDOriginal, pixy.ProductID2K}
				},
			),
			Entry("the update check switch turns the update check off", envUpdateCheck, "off",
				func(cfg *pixy.Config) { cfg.UpdateCheck = false },
			),
			Entry("the firmware check switch turns the firmware check on", envFirmwareCheck, "on",
				func(cfg *pixy.Config) { cfg.FirmwareCheck = true },
			),
		)
	})

	Context("when a variable carries an invalid value", func() {
		DescribeTable(
			"ignores the value and keeps the default",
			func(name, value string) {
				withEnv(name, value)

				Expect(pixy.ConfigFromEnv()).To(Equal(pixy.DefaultConfig()))
			},
			Entry("an unparsable poll interval", envPollInterval, "whenever"),
			Entry("a non-numeric debounce count", envDebounceCount, "many"),
			Entry("an unknown auto strategy", envAuto, "sideways"),
			Entry("an unknown audio mode", envDefaultAudio, "kazoo"),
			Entry("an unknown update-check spelling", envUpdateCheck, "maybe"),
			Entry("an unknown firmware-check spelling", envFirmwareCheck, "maybe"),
			Entry("a list with no valid ids", envExtraIDs, "###"),
		)

		It("keeps the valid entries of a partly invalid id list", func() {
			withEnv(envExtraIDs, "broken,0x00c0,,0x0118")

			Expect(pixy.ConfigFromEnv().ExtraProductIDs).
				To(Equal([]pixy.USBProductID{pixy.ProductIDOriginal, pixy.ProductID2K}))
		})
	})

	Context("when a flag-like variable is spelled", func() {
		// EMEET_PIXYD_DEBUG shares only the true and 1 spellings and does not
		// trim, so it accepts a narrower set than ParseBool.
		DescribeTable(
			"turns debugging on only for its true and 1 spellings",
			func(value string, want bool) {
				withEnv(envDebug, value)

				Expect(pixy.ConfigFromEnv().Debug).To(Equal(want))
			},
			Entry("true", "true", true),
			Entry("the numeric 1", "1", true),
			Entry("an uppercase true", "TRUE", true),
			Entry("a capitalized true", "True", true),
			Entry("false", "false", false),
			Entry("the numeric 0", "0", false),
			Entry("an on spelling", "on", false),
			Entry("a padded true", " true ", false),
		)

		DescribeTable(
			"accepts the documented on and off spellings for the update check",
			func(value string, want bool) {
				withEnv(envUpdateCheck, value)

				Expect(pixy.ConfigFromEnv().UpdateCheck).To(Equal(want))
			},
			Entry("on", "on", true),
			Entry("true", "true", true),
			Entry("the numeric 1", "1", true),
			Entry("enabled", "enabled", true),
			Entry("a padded spelling", " on ", true),
			Entry("off", "off", false),
			Entry("false", "false", false),
			Entry("the numeric 0", "0", false),
			Entry("disabled", "disabled", false),
			Entry("an uppercase spelling", "OFF", false),
		)
	})

	Context("when a boolean value is parsed", func() {
		DescribeTable(
			"accepts the on/off, true/false, 1/0 and enabled/disabled spellings in any case",
			func(value string, want bool) {
				parsed, err := pixy.ParseBool(value)

				Expect(err).NotTo(HaveOccurred())
				Expect(parsed).To(Equal(want))
			},
			Entry("on", "on", true),
			Entry("true", "true", true),
			Entry("the numeric 1", "1", true),
			Entry("enabled", "enabled", true),
			Entry("off", "off", false),
			Entry("false", "false", false),
			Entry("the numeric 0", "0", false),
			Entry("disabled", "disabled", false),
			Entry("an uppercase spelling", "ENABLED", true),
			Entry("a padded spelling", "  off ", false),
		)

		DescribeTable(
			"rejects every other value and still yields false",
			func(value string) {
				parsed, err := pixy.ParseBool(value)

				Expect(err).To(MatchError(ContainSubstring("as a boolean")))
				Expect(parsed).To(BeFalse())
			},
			Entry("the empty string", ""),
			Entry("whitespace only", "   "),
			Entry("yes", "yes"),
			Entry("gibberish", "maybe"),
		)
	})

	Context("when a USB product id is parsed", func() {
		DescribeTable(
			"accepts hex spellings with or without the 0x prefix in any case",
			func(value string, want pixy.USBProductID) {
				parsed, err := pixy.ParseUSBProductID(value)

				Expect(err).NotTo(HaveOccurred())
				Expect(parsed).To(Equal(want))
			},
			Entry("a prefixed id", "0x00c0", pixy.ProductIDOriginal),
			Entry("an unprefixed id", "0118", pixy.ProductID2K),
			Entry("an uppercase prefix and digits", "0X00C0", pixy.ProductIDOriginal),
			Entry("surrounding whitespace", "  0x0118  ", pixy.ProductID2K),
		)

		DescribeTable(
			"rejects input that is not a positive hex number",
			func(value string) {
				parsed, err := pixy.ParseUSBProductID(value)

				Expect(err).To(MatchError(ContainSubstring("invalid USB product ID")))
				Expect(parsed).To(BeZero())
			},
			Entry("gibberish", "camera"),
			Entry("the empty string", ""),
			Entry("zero", "0"),
			Entry("a negative value", "-0x11"),
			Entry("a value beyond 64 bits", "0x111111111111111111"),
		)
	})

	Context("when a comma-separated id list is parsed", func() {
		DescribeTable(
			"collects the valid entries, trimming whitespace and dropping empty items",
			func(value string, want []pixy.USBProductID) {
				Expect(pixy.ParseExtraProductIDs(value)).To(Equal(want))
			},
			Entry("prefixed and unprefixed ids", "0x00c0,0118",
				[]pixy.USBProductID{pixy.ProductIDOriginal, pixy.ProductID2K},
			),
			Entry("whitespace around and between ids", " 0x00c0 , , 0118 ",
				[]pixy.USBProductID{pixy.ProductIDOriginal, pixy.ProductID2K},
			),
			Entry("a single id", "0x00c0", []pixy.USBProductID{pixy.ProductIDOriginal}),
			Entry("the empty string", "", nil),
		)

		It("yields no ids when every entry is invalid", func() {
			Expect(pixy.ParseExtraProductIDs("nope,never")).To(BeEmpty())
		})
	})

	Context("when a configuration is validated", func() {
		It("accepts the default configuration", func() {
			Expect(pixy.DefaultConfig().Validate()).To(Succeed())
		})

		DescribeTable(
			"rejects an invalid field with an error naming the problem",
			func(broken func(*pixy.Config), message string) {
				cfg := configWith(broken)

				Expect(cfg.Validate()).To(MatchError(ContainSubstring(message)))
			},
			Entry(
				"an empty state directory",
				func(cfg *pixy.Config) { cfg.StateDir = "" },
				"state directory must not be empty",
			),
			Entry(
				"a non-positive poll interval",
				func(cfg *pixy.Config) { cfg.PollInterval = notPositive },
				"poll interval must be positive",
			),
			Entry(
				"a non-positive debounce count",
				func(cfg *pixy.Config) { cfg.DebounceCount = notPositive },
				"debounce count must be positive",
			),
			Entry(
				"an empty web address",
				func(cfg *pixy.Config) { cfg.WebAddr = "" },
				"web address must not be empty",
			),
			Entry(
				"an unknown auto strategy",
				func(cfg *pixy.Config) { cfg.AutoMode = pixy.AutoMode("bogus") },
				"invalid auto mode in config",
			),
			Entry(
				"an unknown audio mode",
				func(cfg *pixy.Config) { cfg.DefaultAudio = pixy.AudioMode("bogus") },
				"invalid default audio mode in config",
			),
		)

		It("reports every invalid field in one error", func() {
			cfg := configWith(func(cfg *pixy.Config) {
				cfg.StateDir = ""
				cfg.WebAddr = ""
			})

			err := cfg.Validate()

			Expect(err).To(MatchError(ContainSubstring("state directory must not be empty")))
			Expect(err).To(MatchError(ContainSubstring("web address must not be empty")))
		})
	})

	Context("when paths derive from the state directory", func() {
		It("places the state file inside the state directory", func() {
			cfg := pixy.Config{StateDir: customStateDir}

			Expect(cfg.StateFile()).To(Equal(customStateDir + "/state.json"))
		})

		It("places the control socket inside the state directory", func() {
			cfg := pixy.Config{StateDir: customStateDir}

			Expect(cfg.SocketPath()).To(Equal(customStateDir + "/control.sock"))
		})

		It("keeps a trailing slash on the state directory verbatim", func() {
			// StateFile concatenates without normalization, so a trailing slash
			// doubles the separator.
			cfg := pixy.Config{StateDir: customStateDir + "/"}

			Expect(cfg.StateFile()).To(Equal(customStateDir + "//state.json"))
		})
	})
})
