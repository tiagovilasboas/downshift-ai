// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package contextopt

// CCRSamplesEnabled resolves the raw-sample switch for output no compressor
// handled. ccrEnv is DOWNSHIFT_CCR: its "0" keeps no output, whatever else is
// set. env is DOWNSHIFT_CCR_SAMPLES ("1" on, "0" off, wins over the file).
// Otherwise it is on unless
// the file says "ccr_samples": false.
func CCRSamplesEnabled(cfg Config, cfgErr error, env, ccrEnv string) bool {
	if ccrEnv == "0" {
		return false
	}
	switch env {
	case "1":
		return true
	case "0":
		return false
	}
	if cfgErr != nil || cfg.CCRSamples == nil {
		return true
	}
	return *cfg.CCRSamples
}
