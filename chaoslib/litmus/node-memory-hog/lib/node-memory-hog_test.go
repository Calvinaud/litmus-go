package lib

import (
	"os"
	"testing"

	"github.com/litmuschaos/litmus-go/pkg/generic/node-memory-hog/environment"
	experimentTypes "github.com/litmuschaos/litmus-go/pkg/generic/node-memory-hog/types"
)

func TestCalculateMemoryConsumptionFromEnvironment(t *testing.T) {
	testCases := []struct {
		name string
		env  map[string]string
		want string
	}{
		{
			name: "empty percentage with mebibytes",
			env: map[string]string{
				"MEMORY_CONSUMPTION_PERCENTAGE": "",
				"MEMORY_CONSUMPTION_MEBIBYTES":  "2000",
			},
			want: "2000m",
		},
		{
			name: "omitted percentage with mebibytes",
			env:  map[string]string{"MEMORY_CONSUMPTION_MEBIBYTES": "2000"},
			want: "2000m",
		},
		{
			name: "zero percentage with mebibytes",
			env: map[string]string{
				"MEMORY_CONSUMPTION_PERCENTAGE": "0",
				"MEMORY_CONSUMPTION_MEBIBYTES":  "2000",
			},
			want: "2000m",
		},
		{
			name: "empty mebibytes with percentage",
			env: map[string]string{
				"MEMORY_CONSUMPTION_PERCENTAGE": "25",
				"MEMORY_CONSUMPTION_MEBIBYTES":  "",
			},
			want: "50%",
		},
		{
			name: "omitted mebibytes with percentage",
			env:  map[string]string{"MEMORY_CONSUMPTION_PERCENTAGE": "25"},
			want: "50%",
		},
		{
			name: "both empty use default",
			env: map[string]string{
				"MEMORY_CONSUMPTION_PERCENTAGE": "",
				"MEMORY_CONSUMPTION_MEBIBYTES":  "",
			},
			want: "30%",
		},
		{
			name: "both omitted use default",
			want: "30%",
		},
		{
			name: "both zero use default",
			env: map[string]string{
				"MEMORY_CONSUMPTION_PERCENTAGE": "0",
				"MEMORY_CONSUMPTION_MEBIBYTES":  "0",
			},
			want: "30%",
		},
		{
			name: "percentage takes precedence",
			env: map[string]string{
				"MEMORY_CONSUMPTION_PERCENTAGE": "25",
				"MEMORY_CONSUMPTION_MEBIBYTES":  "2000",
			},
			want: "50%",
		},
		{
			name: "mebibyte range",
			env:  map[string]string{"MEMORY_CONSUMPTION_MEBIBYTES": "2000-2000"},
			want: "2000m",
		},
		{
			name: "percentage range",
			env:  map[string]string{"MEMORY_CONSUMPTION_PERCENTAGE": "25-25"},
			want: "50%",
		},
		{
			name: "percentage capped at allocatable memory",
			env:  map[string]string{"MEMORY_CONSUMPTION_PERCENTAGE": "75"},
			want: "100%",
		},
		{
			name: "mebibytes capped at allocatable memory",
			env:  map[string]string{"MEMORY_CONSUMPTION_MEBIBYTES": "8192"},
			want: "4194304k",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			for _, key := range []string{"MEMORY_CONSUMPTION_PERCENTAGE", "MEMORY_CONSUMPTION_MEBIBYTES"} {
				t.Setenv(key, "")
				if err := os.Unsetenv(key); err != nil {
					t.Fatalf("unset %s: %v", key, err)
				}
			}
			for key, value := range testCase.env {
				t.Setenv(key, value)
			}
			t.Setenv("NUMBER_OF_WORKERS", "1")
			t.Setenv("NODES_AFFECTED_PERC", "0")
			t.Setenv("SEQUENCE", "parallel")

			var details experimentTypes.ExperimentDetails
			environment.GetENV(&details)
			setChaosTunables(&details)

			got, err := calculateMemoryConsumption(&details, 8*1024*1024*1024, 4*1024*1024*1024)
			if err != nil {
				t.Fatalf("calculate memory consumption: %v", err)
			}
			if got != testCase.want {
				t.Errorf("memory consumption = %q, want %q", got, testCase.want)
			}
		})
	}
}
