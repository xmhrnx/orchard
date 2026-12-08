package forge

import "testing"

func TestParseRemote(t *testing.T) {
	cases := []struct {
		in   string
		want RemoteLocation
		ok   bool
	}{
		{"https://github.com/owner/name.git", RemoteLocation{"github.com", "owner/name"}, true},
		{"git@gitlab.com:group/sub/name.git", RemoteLocation{"gitlab.com", "group/sub/name"}, true},
		{"ssh://git@codeberg.org:22/owner/name", RemoteLocation{"codeberg.org", "owner/name"}, true},
		{"https://user@bitbucket.org/team/repo.git/", RemoteLocation{"bitbucket.org", "team/repo"}, true},
		{"GitHub.com:Owner/Name", RemoteLocation{"github.com", "Owner/Name"}, true},
		{"  git@host.example:a/b  ", RemoteLocation{"host.example", "a/b"}, true},
		{"", RemoteLocation{}, false},
		{"/srv/git/repo", RemoteLocation{}, false},
		{"./dir:with/colon", RemoteLocation{}, false},
		{`C:\src\repo`, RemoteLocation{}, false},
		{"C:/src/repo", RemoteLocation{}, false},
		{"d:/src/repo", RemoteLocation{}, false},
		{"git@github.com:name", RemoteLocation{}, false},
		{"file:///srv/git/repo", RemoteLocation{}, false},
		{"https://github.com/single", RemoteLocation{}, false},
	}
	for _, c := range cases {
		got, ok := ParseRemote(c.in)
		if ok != c.ok || got != c.want {
			t.Errorf("ParseRemote(%q) = %+v, %v; want %+v, %v", c.in, got, ok, c.want, c.ok)
		}
	}
}
