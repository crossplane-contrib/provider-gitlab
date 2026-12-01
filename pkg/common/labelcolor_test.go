/*
Copyright 2026 The Crossplane Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package common

import "testing"

func TestIsLabelColorEqual(t *testing.T) {
	cases := map[string]struct {
		desired  string
		observed string
		want     bool
	}{
		"SameHex":             {desired: "#428BCA", observed: "#428BCA", want: true},
		"HexDifferentCase":    {desired: "#428bca", observed: "#428BCA", want: true},
		"ShortHex":            {desired: "#fff", observed: "#FFF", want: true},
		"ColorName":           {desired: "red", observed: "#FF0000", want: true},
		"ColorNameMixedCase":  {desired: "RebeccaPurple", observed: "#663399", want: true},
		"SurroundingSpace":    {desired: " #428bca ", observed: "#428BCA", want: true},
		"DifferentHex":        {desired: "#428BCA", observed: "#FF0000", want: false},
		"ColorNameOtherColor": {desired: "red", observed: "#00FF00", want: false},
		"ShortVsLongHex":      {desired: "#fff", observed: "#FFFFFF", want: false},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if got := IsLabelColorEqual(tc.desired, tc.observed); got != tc.want {
				t.Errorf("IsLabelColorEqual(%q, %q) = %v, want %v", tc.desired, tc.observed, got, tc.want)
			}
		})
	}
}
