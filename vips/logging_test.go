package vips

import (
	"bytes"
	"log"
	"os"
	"regexp"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func captureOutput(f func()) string {
	var buf bytes.Buffer
	log.SetOutput(&buf)
	f()
	log.SetOutput(os.Stderr)
	return buf.String()
}

func Test_DefaultLogging(t *testing.T) {
	require.NoError(t, Startup(nil))
	LoggingSettings(nil, LogLevelInfo)

	output := captureOutput(func() {
		govipsLog("test", LogLevelInfo, "abcde12345")
	})
	dateRegexp := regexp.MustCompile(`[0-9\/\:]+ `)
	output = dateRegexp.ReplaceAllString(output, "")
	assert.Equal(t, "[test.info] abcde12345\n", output)
}

func Test_LoggingVerbosity(t *testing.T) {
	require.NoError(t, Startup(nil))
	LoggingSettings(nil, LogLevelMessage)

	output := captureOutput(func() {
		govipsLog("test", LogLevelMessage, "abcde12345")
	})
	dateRegexp := regexp.MustCompile(`[0-9\/\:]+ `)
	output = dateRegexp.ReplaceAllString(output, "")
	assert.Equal(t, "[test.message] abcde12345\n", output)

	output2 := captureOutput(func() {
		govipsLog("test", LogLevelInfo, "fghji67890")
	})
	assert.Equal(t, "", output2)
}

func Test_LoggingHandler(t *testing.T) {
	require.NoError(t, Startup(nil))

	var mu sync.Mutex
	var testDomain string
	var testVerbosity LogLevel
	var testMessage string
	testHandler := func(domain string, verbosity LogLevel, message string) {
		// Finalizers and libvips may log on other goroutines while this
		// test reads the captured values.
		if domain != "domain" {
			return
		}
		mu.Lock()
		testDomain = domain
		testVerbosity = verbosity
		testMessage = message
		mu.Unlock()
	}
	LoggingSettings(testHandler, LogLevelInfo)

	govipsLog("domain", LogLevelCritical, "abcde12345")
	mu.Lock()
	defer mu.Unlock()
	assert.Equal(t, "domain", testDomain)
	assert.Equal(t, LogLevelCritical, testVerbosity)
	assert.Equal(t, "abcde12345", testMessage)
}
