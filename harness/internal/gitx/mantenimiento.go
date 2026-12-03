package gitx

// EntornoSinMantenimiento impide que Git deje mantenimiento automático en segundo plano.
func EntornoSinMantenimiento() map[string]string {
	return map[string]string{
		"GIT_CONFIG_COUNT":   "3",
		"GIT_CONFIG_KEY_0":   "maintenance.auto",
		"GIT_CONFIG_VALUE_0": "false",
		"GIT_CONFIG_KEY_1":   "gc.auto",
		"GIT_CONFIG_VALUE_1": "0",
		"GIT_CONFIG_KEY_2":   "gc.autoDetach",
		"GIT_CONFIG_VALUE_2": "false",
	}
}
