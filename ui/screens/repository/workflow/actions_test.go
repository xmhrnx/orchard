package workflow

import "testing"

func TestWorkflowConfirmationLabels(t *testing.T) {
	for _, tc := range []struct {
		action           runAction
		count            int
		dismiss, confirm string
	}{
		{actCancel, 1, "Keep running", "Cancel run"},
		{actCancel, 2, "Keep running", "Cancel runs"},
		{actRerun, 1, "Cancel", "Re-run"},
		{actDelete, 2, "Cancel", "Delete"},
	} {
		dismiss, confirm := tc.action.buttonLabels(tc.count)
		if dismiss != tc.dismiss || confirm != tc.confirm {
			t.Errorf("%s (%d runs): got %q and %q, want %q and %q", tc.action.verb(), tc.count, dismiss, confirm, tc.dismiss, tc.confirm)
		}
	}
}
