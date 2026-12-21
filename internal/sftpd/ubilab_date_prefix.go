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
	"strings"
	"time"
)

const (
	ubilabDatePrefixEnv           = "UBILAB_SFTPGO_DATE_PREFIX_EXAMPLE"
	ubilabDatePrefixDefaultLayout = "2006/01/02"
)

// insertPrefixWithConf inserts the date t before the file name, using the Go
// time layout read from UBILAB_SFTPGO_DATE_PREFIX_EXAMPLE (default 2006/01/02).
func insertPrefixWithConf(name string, t time.Time) string {
	layout, ok := os.LookupEnv(ubilabDatePrefixEnv)
	if !ok {
		layout = ubilabDatePrefixDefaultLayout
	}
	return insertPrefix(name, t, layout)
}

// insertPrefix returns name with t, formatted using layout, inserted before the last path element.
func insertPrefix(name string, t time.Time, layout string) string {
	parts := strings.Split(name, "/")
	last := parts[len(parts)-1]
	parts[len(parts)-1] = t.Format(layout) + "/" + last
	return strings.Join(parts, "/")
}
