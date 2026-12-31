package checks

import "testing"

func TestSSLWarningFiresOncePerTighterThreshold(t *testing.T) {
	// Given: a certificate that is renewed in between the checks below.
	steps := []struct {
		name     string
		daysLeft int64
		warned   int64
		wantSet  int64
		wantFire bool
	}{
		{"outside every threshold", 45, 0, 0, false},
		{"first crosses 30", 29, 0, 30, true},
		{"still inside 30", 20, 30, 30, false},
		{"crosses 14", 13, 30, 14, true},
		{"crosses 7", 6, 14, 7, true},
		{"expired certificate stays at 7", -1, 7, 7, false},
		{"renewed certificate re-arms", 90, 7, 0, false},
		{"warns again on the new certificate", 25, 0, 30, true},
	}

	for _, step := range steps {
		t.Run(step.name, func(t *testing.T) {
			// When: a check reads the certificate's days left.
			gotSet, gotFire := sslWarning(step.warned, step.daysLeft)

			// Then: the stored threshold and whether to notify match.
			if gotSet != step.wantSet || gotFire != step.wantFire {
				t.Fatalf("sslWarning(%d, %d) = (%d, %v), want (%d, %v)",
					step.warned, step.daysLeft, gotSet, gotFire, step.wantSet, step.wantFire)
			}
		})
	}
}
