// Copyright (C) 2019 Nicola Murino
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published
// by the Free Software Foundation, version 3.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program. If not, see <https://www.gnu.org/licenses/>.

package sftpd

import (
	"os"
	"testing"
	"time"
)

func TestInsertPrefix(t *testing.T) {
	const file = "ubi-sftpgo/biopyrenees/resultats_valides/R2200018.j1.pdf"
	at := time.Date(2023, 1, 1, 14, 30, 45, 0, time.UTC)

	tests := []struct {
		name   string
		path   string
		layout string
		want   string
	}{
		{"CA10 default layout", file, "2006/01/02", "ubi-sftpgo/biopyrenees/resultats_valides/2023/01/01/R2200018.j1.pdf"},
		{"CA11 year only", file, "2006", "ubi-sftpgo/biopyrenees/resultats_valides/2023/R2200018.j1.pdf"},
		{"CA11 full time", file, "2006/01/02/15/04/05", "ubi-sftpgo/biopyrenees/resultats_valides/2023/01/01/14/30/45/R2200018.j1.pdf"},
		{"CA12 file at root", "/x.hpr", "2006/01/02", "/2023/01/01/x.hpr"},
		{"CA12 already dated folder", "/IN/2023/01/01/x.hpr", "2006/01/02", "/IN/2023/01/01/2023/01/01/x.hpr"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := insertPrefix(tt.path, at, tt.layout); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}

	t.Run("CA13 default layout without variable", func(t *testing.T) {
		t.Setenv(ubilabDatePrefixEnv, "")
		if err := os.Unsetenv(ubilabDatePrefixEnv); err != nil {
			t.Fatal(err)
		}
		want := "ubi-sftpgo/biopyrenees/resultats_valides/2023/01/01/R2200018.j1.pdf"
		if got := insertPrefixWithConf(file, at); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("CA14 layout from variable", func(t *testing.T) {
		t.Setenv(ubilabDatePrefixEnv, "2006")
		want := "ubi-sftpgo/biopyrenees/resultats_valides/2023/R2200018.j1.pdf"
		if got := insertPrefixWithConf(file, at); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})
}
