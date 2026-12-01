package argocd

import (
	"fmt"
	"testing"
)

func TestMetadataIsInternalKey(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		Key      string
		Expected bool
	}{
		{"", false},
		{"anyKey", false},
		{"any.hostname.io", false},
		{"any.hostname.com/with/path", false},
		{"any.kubernetes.io", true},
		{"kubernetes.io", true},
		{"notified.notifications.argoproj.io", true},
		{"argocd.argoproj.io/refresh", true},
		{"argocd.argoproj.io/hydrate", true},
		{"argocd.argoproj.io/refresh-timestamp", true},
		{"argocd.argoproj.io/hydrate-timestamp", true},
		{"argocd.argoproj.io/sync-wave", false},
		{"argocd.argoproj.io/manifest-generate-paths", false},
	}
	for i, tc := range testCases {
		t.Run(fmt.Sprintf("%d", i), func(t *testing.T) {
			t.Parallel()

			isInternal := metadataIsInternalKey(tc.Key)
			if tc.Expected && isInternal != tc.Expected {
				t.Fatalf("Expected %q to be internal", tc.Key)
			}

			if !tc.Expected && isInternal != tc.Expected {
				t.Fatalf("Expected %q not to be internal", tc.Key)
			}
		})
	}
}

func TestMetadataRemoveInternalKeys(t *testing.T) {
	t.Parallel()

	// What Argo CD 3.6 leaves on an Application after a refresh from the UI or
	// `argocd app get --refresh`, next to a user-managed annotation.
	live := func() map[string]string {
		return map[string]string{
			"argocd.argoproj.io/refresh":           "normal",
			"argocd.argoproj.io/refresh-timestamp": "2026-11-30T13:35:45.031356738Z",
			"argocd.argoproj.io/hydrate":           "normal",
			"argocd.argoproj.io/hydrate-timestamp": "2026-11-30T13:35:45.031356738Z",
			"argocd.argoproj.io/sync-wave":         "1",
		}
	}

	testCases := []struct {
		Name       string
		Configured map[string]interface{}
		Expected   []string
	}{
		{
			Name:       "not configured",
			Configured: map[string]interface{}{"argocd.argoproj.io/sync-wave": "1"},
			Expected:   []string{"argocd.argoproj.io/sync-wave"},
		},
		{
			Name:       "nil configuration",
			Configured: nil,
			Expected:   []string{"argocd.argoproj.io/sync-wave"},
		},
		{
			Name: "explicitly configured internal key is kept",
			Configured: map[string]interface{}{
				"argocd.argoproj.io/sync-wave":         "1",
				"argocd.argoproj.io/hydrate-timestamp": "x",
			},
			Expected: []string{"argocd.argoproj.io/hydrate-timestamp", "argocd.argoproj.io/sync-wave"},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()

			got := metadataRemoveInternalKeys(live(), tc.Configured)
			if len(got) != len(tc.Expected) {
				t.Fatalf("Expected keys %v, got %v", tc.Expected, got)
			}

			for _, k := range tc.Expected {
				if _, ok := got[k]; !ok {
					t.Fatalf("Expected key %q to be kept, got %v", k, got)
				}
			}
		})
	}
}
