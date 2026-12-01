// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import "testing"

// Only the padding between columns goes: a filesystem name or a mount point
// with a space ("map auto_home", "/Volumes/Backup Disk") stays as printed.
func TestCompressDfUsage(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{"macos",
			"Filesystem        Size    Used   Avail Capacity iused ifree %iused  Mounted on\n" +
				"/dev/disk3s1s1   460Gi    15Gi   150Gi    10%    459k  1.6G    0%   /\n" +
				"map auto_home      0Bi     0Bi     0Bi   100%       0     0     -   /System/Volumes/Data/home\n" +
				"/dev/disk4s1     852Mi   783Mi    69Mi    92%     633  4.3G    0%   /Volumes/Backup Disk\n",
			"Filesystem Size Used Avail Capacity iused ifree %iused Mounted on\n" +
				"/dev/disk3s1s1 460Gi 15Gi 150Gi 10% 459k 1.6G 0% /\n" +
				"map auto_home 0Bi 0Bi 0Bi 100% 0 0 - /System/Volumes/Data/home\n" +
				"/dev/disk4s1 852Mi 783Mi 69Mi 92% 633 4.3G 0% /Volumes/Backup Disk\n"},
		{"linux",
			"Filesystem      Size  Used Avail Use% Mounted on\n" +
				"udev            7.8G     0  7.8G   0% /dev\n" +
				"/dev/nvme0n1p2  468G  201G  244G  46% /\n",
			"Filesystem Size Used Avail Use% Mounted on\nudev 7.8G 0 7.8G 0% /dev\n/dev/nvme0n1p2 468G 201G 244G 46% /\n"},
		{"linux -k, decimal comma",
			"Filesystem     1K-blocks      Used Available Use% Mounted on\n" +
				"/dev/sda1      959786032 641234567 269707761  71% /mnt/data\n" +
				"tmpfs                1,5       1,0       0,5  67% /run/x\n",
			"Filesystem 1K-blocks Used Available Use% Mounted on\n/dev/sda1 959786032 641234567 269707761 71% /mnt/data\ntmpfs 1,5 1,0 0,5 67% /run/x\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			out, ok, why := compressDfUsage([]byte(c.in))
			if !ok || string(out) != c.want || !IsLosslessReason(why) {
				t.Fatalf("ok=%v (%s)\n%s\nwant:\n%s", ok, why, out, c.want)
			}
		})
	}
}

func TestCompressDfUsageStaysRaw(t *testing.T) {
	for _, in := range []string{
		// A long filesystem name wraps its values onto the next line.
		"Filesystem           1K-blocks      Used Available Use% Mounted on\n/dev/mapper/vg0-root-volume\n                      41152736  10345678  28693924  27% /\n",
		// Not a df header.
		"Size Used Avail\n1G 2G 3G\n",
		// A row with no mount point.
		"Filesystem Size Used Avail Use% Mounted on\nudev       7.8G 0    7.8G  0%\n",
		// Nothing to strip.
		"Filesystem Size Used Avail Use% Mounted on\nudev 7.8G 0 7.8G 0% /dev\n",
	} {
		if out, ok, _ := compressDfUsage([]byte(in)); ok || string(out) != in {
			t.Errorf("compacted %q:\n%s", in, out)
		}
	}
}
