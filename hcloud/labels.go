package hcloud

import (
	"fmt"
	"regexp"
)

var keyRegexp = regexp.MustCompile(
	`^([a-z0-9A-Z]((?:[\-_.]|[a-z0-9A-Z]){0,253}[a-z0-9A-Z])?/)?[a-z0-9A-Z]((?:[\-_.]|[a-z0-9A-Z]|){0,61}[a-z0-9A-Z])?$`)
var valueRegexp = regexp.MustCompile(`^(([a-z0-9A-Z](?:[\-_.]|[a-z0-9A-Z]){0,61})?[a-z0-9A-Z]$|$)`)

func ValidateResourceLabels(labels map[string]any) (bool, error) {
	for k, v := range labels {
		if match := keyRegexp.MatchString(k); !match {
			return false, fmt.Errorf("label key '%s' is not correctly formatted", k)
		}

		value, ok := v.(string)
		if !ok {
			return false, fmt.Errorf("label value '%v' (key: %s) is not a string", v, k)
		}
		if match := valueRegexp.MatchString(value); !match {
			return false, fmt.Errorf("label value '%s' (key: %s) is not correctly formatted", value, k)
		}
	}
	return true, nil
}
