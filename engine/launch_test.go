package main

import ("reflect"; "testing")

func TestLunarLaunchArgs(t *testing.T) {
    cases := []struct{ profile, server string; window bool; want []string }{
        {"", "", false, []string{"lunarclient://launch"}},
        {"", "", true, []string{"lunarclient://launch?showWindow=true"}},
        {"My 1.8.9", "", false, []string{"--launch=My 1.8.9"}},
        {"", "hypixel.net", false, []string{"--server=hypixel.net"}},
        {"My 1.8.9", "example.org:25565", true, []string{"--launch=My 1.8.9", "--server=example.org:25565", "--show-window"}},
        {"--test", "", false, []string{"--launch=--test"}},
    }
    for _, c := range cases {
        if got := lunarLaunchArgs(c.profile,c.server,c.window); !reflect.DeepEqual(got,c.want) { t.Errorf("got %q want %q",got,c.want) }
    }
}
