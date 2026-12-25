package config

import "testing"

// TestTheConsentRetentionPeriod holds the period to a whole number of days, and to being set by
// the operator alone: there is no default anywhere in the tree (D-2; AD-20). The loader takes
// the space around every variable's value away, so a value of spaces alone is no period, and
// only a space inside a number is refused.
func TestTheConsentRetentionPeriod(t *testing.T) {
	const name = "INSTANCE_CONSENT_RETENTION_DAYS"
	for _, env := range []map[string]string{base(), with(map[string]string{name: ""}), with(map[string]string{name: " "})} {
		if c, err := loadEnv(env); err != nil || c.ConsentRetentionDays != 0 {
			t.Errorf("unset: %d days, %v; want none, and a start", c.ConsentRetentionDays, err)
		}
	}
	for v, want := range map[string]int{"1": 1, "400": 400, "36500": 36500, " 30 ": 30} {
		if c, err := loadEnv(with(map[string]string{name: v})); err != nil || c.ConsentRetentionDays != want {
			t.Errorf("%s: %d, %v", v, c.ConsentRetentionDays, err)
		}
	}
	for _, v := range []string{"0", "36501", "99999", "-1", "+1", "01", "1.5", "30d", "3 0", "1e3", "\u0663"} {
		_, err := loadEnv(with(map[string]string{name: v}))
		refused(t, name+"="+v, err, ErrInvalid, name)
	}
	found := false
	for _, v := range variables {
		if v.name == name {
			found = true
			if v.fallback != "" || v.required {
				t.Errorf("the variable has the fallback %q and required %t: it has neither", v.fallback, v.required)
			}
		}
	}
	if !found {
		t.Error("the table does not hold the variable")
	}
}
