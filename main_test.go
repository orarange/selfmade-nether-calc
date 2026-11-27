package main

import "testing"

func TestConvert(t *testing.T) {
	cases := []struct {
		mode         string
		x, z         int
		wantX, wantZ int
	}{
		{toNether, 800, -800, 100, -100},
		{toNether, 7, -1, 0, -1},
		{toNether, -9, 15, -2, 1},
		{toOverworld, 100, -3, 800, -24},
	}
	for _, c := range cases {
		gx, gz := convert(c.mode, c.x, c.z)
		if gx != c.wantX || gz != c.wantZ {
			t.Errorf("convert(%s, %d, %d) = %d, %d; want %d, %d", c.mode, c.x, c.z, gx, gz, c.wantX, c.wantZ)
		}
	}
}

func TestParseCoords(t *testing.T) {
	if x, z, err := parseCoords("100 64 -200"); err != nil || x != 100 || z != -200 {
		t.Errorf("3 つの数: %d %d %v", x, z, err)
	}
	if x, z, err := parseCoords("100, -200"); err != nil || x != 100 || z != -200 {
		t.Errorf("2 つの数: %d %d %v", x, z, err)
	}
	for _, bad := range []string{"1", "a b", "1 2 3 4"} {
		if _, _, err := parseCoords(bad); err == nil {
			t.Errorf("%q はエラーになるはず", bad)
		}
	}
}
