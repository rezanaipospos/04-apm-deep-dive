package nragent

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/newrelic/go-agent/v3/newrelic"
)

// Swarm mounts the ingest license key here. Compose lab keeps using the env var.
var licenseSecretPath = "/run/secrets/newrelic_license_key"

// New creates a New Relic application for one microservice.
// License key: Docker secret newrelic_license_key, then NEW_RELIC_LICENSE_KEY.
// Apdex T for Go apps is configured in New Relic UI (Settings → Application);
// apdexT is kept for lab documentation (default 500ms) and logged at startup.
func New(serviceName string, apdexT time.Duration) (*newrelic.Application, error) {
	key := licenseKey()
	if key == "" {
		log.Printf("nragent: license key kosong (secret %s atau env NEW_RELIC_LICENSE_KEY) — %s tidak bisa start", licenseSecretPath, serviceName)
	}
	if apdexT <= 0 {
		apdexT = 500 * time.Millisecond
	}
	log.Printf("nragent: %s starting (lab Apdex T hint=%s — set threshold di NR UI Settings→Application)", serviceName, apdexT)

	forwardLogs := envBool("NEW_RELIC_APPLICATION_LOGGING_FORWARDING_ENABLED", true)

	app, err := newrelic.NewApplication(
		newrelic.ConfigAppName(serviceName),
		newrelic.ConfigLicense(key),
		newrelic.ConfigDistributedTracerEnabled(true),
		newrelic.ConfigAppLogEnabled(true),
		newrelic.ConfigAppLogForwardingEnabled(forwardLogs),
		newrelic.ConfigAppLogMetricsEnabled(true),
		newrelic.ConfigAppLogDecoratingEnabled(false), // we emit structured JSON ourselves with trace.id
		func(c *newrelic.Config) {
			if os.Getenv("NEW_RELIC_LOG") == "debug" {
				c.Logger = newrelic.NewDebugLogger(os.Stdout)
			}
			if env := os.Getenv("DEPLOY_ENV"); env != "" {
				if c.Labels == nil {
					c.Labels = map[string]string{}
				}
				c.Labels["environment"] = env
				c.Labels["lab"] = "apm-deep-dive"
			}
		},
	)
	if err != nil {
		return nil, fmt.Errorf("newrelic.NewApplication: %w", err)
	}

	go func() {
		if err := app.WaitForConnection(10 * time.Second); err != nil {
			log.Printf("nragent: %s belum connect ke New Relic: %v (traffic tetap dilayani)", serviceName, err)
		} else {
			log.Printf("nragent: %s connected to New Relic (log_forwarding=%v)", serviceName, forwardLogs)
		}
	}()

	return app, nil
}

func licenseKey() string {
	b, err := os.ReadFile(licenseSecretPath)
	if err == nil {
		if key := strings.TrimSpace(string(b)); key != "" {
			log.Printf("nragent: license key dibaca dari secret %s", licenseSecretPath)
			return key
		}
		log.Printf("nragent: secret %s kosong, lanjut ke env NEW_RELIC_LICENSE_KEY", licenseSecretPath)
	} else if !os.IsNotExist(err) {
		log.Printf("nragent: gagal membaca secret %s: %v", licenseSecretPath, err)
	}
	return strings.TrimSpace(os.Getenv("NEW_RELIC_LICENSE_KEY"))
}

func envBool(key string, def bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return def
	}
	return b
}
