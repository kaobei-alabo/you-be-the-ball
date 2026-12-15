package kit

import (
	"bufio"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// designChar is what design.md's "The 14 社畜" says of one 社畜.
type designChar struct {
	name, role                      string
	hp, speed, dmg, interval, reach float64
	hpLvl, dmgLvl                   float64
	atk                             string
	shot                            float64 // 0 if the text gives none
	ab                              [3]string
	cd                              [3]float64
}

var (
	reStats = regexp.MustCompile(`^\s*(\d+)\. (\S+) \([^)]*\) — (\w+)[.,].*?(\d+) / (\d+) / (\d+) / ([\d.]+) / (\d+); \+(\d+), \+(\d+)\.`)
	reAtk   = regexp.MustCompile(`^\s*Attack (.+?): (.*)`)
	reShot  = regexp.MustCompile(` at (\d+) px/s`)
	reAb    = regexp.MustCompile(`^\s*([123]) (.+?) \(cd (\d+)\):`)
)

// readDesign parses design.md's 社畜 section: the stat line, the attack
// line and the three ability lines of each, in the document's order.
func readDesign(t *testing.T) []designChar {
	t.Helper()
	f, err := os.Open("../../docs/design.md")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var out []designChar
	num := func(s string) float64 {
		v, err := strconv.ParseFloat(s, 64)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if m := reStats.FindStringSubmatch(line); m != nil {
			out = append(out, designChar{name: m[2], role: m[3], hp: num(m[4]), speed: num(m[5]), dmg: num(m[6]),
				interval: num(m[7]), reach: num(m[8]), hpLvl: num(m[9]), dmgLvl: num(m[10])})
			continue
		}
		if len(out) == 0 {
			continue
		}
		c := &out[len(out)-1]
		if m := reAtk.FindStringSubmatch(line); m != nil && c.atk == "" {
			c.atk = m[1]
			if s := reShot.FindStringSubmatch(m[2]); s != nil {
				c.shot = num(s[1])
			}
		} else if m := reAb.FindStringSubmatch(line); m != nil {
			k := int(num(m[1])) - 1
			c.ab[k], c.cd[k] = m[2], num(m[3])
		}
	}
	if len(out) != NChars {
		t.Fatalf("design.md: found %d 社畜, want %d", len(out), NChars)
	}
	return out
}

var roleWords = map[string]Role{"tank": RoleTank, "fighter": RoleFighter, "assassin": RoleAssassin,
	"marksman": RoleMarksman, "mage": RoleMage, "support": RoleSupport}

// TestKitIsDesignMd: every 社畜's stats, growth, attack name and shot
// speed, role and ability names and cooldowns are exactly design.md's.
func TestKitIsDesignMd(t *testing.T) {
	for i, d := range readDesign(t) {
		c := Get(CharID(i))
		a := &c.Atk
		got := designChar{name: c.Name, hp: c.HP, speed: c.Speed, dmg: a.Dmg, interval: float64(a.Interval),
			reach: a.Reach, hpLvl: c.HPLvl, dmgLvl: a.DmgLvl, atk: a.Name, shot: d.shot}
		want := d
		want.role, want.ab, want.cd = "", [3]string{}, [3]float64{}
		if d.shot > 0 && a.ShotSpeed != d.shot {
			t.Errorf("%s: shot speed %v, design.md %v", c.Name, a.ShotSpeed, d.shot)
		}
		if got != want {
			t.Errorf("社畜 %d:\n kit    %+v\n design %+v", i, got, want)
		}
		if r, ok := roleWords[d.role]; !ok || r != c.Role {
			t.Errorf("%s: role %d, design.md says %q", c.Name, c.Role, d.role)
		}
		for k := range 3 {
			if c.Ab[k].Name != d.ab[k] || float64(c.Ab[k].CD) != d.cd[k] {
				t.Errorf("%s ability %d: %q cd %v, design.md %q cd %v", c.Name, k+1, c.Ab[k].Name, c.Ab[k].CD, d.ab[k], d.cd[k])
			}
		}
	}
}

// TestMeleeAndRanged: the six 社畜 design.md files as melee (its "Melee"
// list and 稽核) have no shot; every other one shoots.
func TestMeleeAndRanged(t *testing.T) {
	melee := map[string]bool{"主管": true, "客服": true, "業務": true, "總務": true, "實習生": true, "稽核": true}
	for _, c := range All() {
		if c.Melee != melee[c.Name] || (c.Atk.ShotSpeed > 0) == c.Melee {
			t.Errorf("%s: melee %v, shot speed %v", c.Name, c.Melee, c.Atk.ShotSpeed)
		}
		if !c.Melee && c.Atk.ShotSpeed < 300 {
			t.Errorf("%s: a shot at %v px/s", c.Name, c.Atk.ShotSpeed)
		}
	}
	if !strings.Contains(Get(CharHR).Atk.Name, "公文") || Get(CharHR).Atk.ShotSpeed != HRShotSpeed {
		t.Errorf("人資's memo: %+v", Get(CharHR).Atk)
	}
}

// reRegen is one row of design.md's "Health regeneration" table.
var reRegen = regexp.MustCompile(`^\| (\S+) \| ([\d.]+) \| \+([\d.]+) \|$`)

// TestRegenIsDesignMd: every 社畜's regeneration and its growth per level
// are exactly design.md's table (section "Health regeneration").
func TestRegenIsDesignMd(t *testing.T) {
	b, err := os.ReadFile("../../docs/design.md")
	if err != nil {
		t.Fatal(err)
	}
	text := string(b)
	i := strings.Index(text, "## Health regeneration")
	if i < 0 {
		t.Fatal("design.md has no Health regeneration section")
	}
	want := map[string][2]float64{}
	for _, line := range strings.Split(text[i:], "\n") {
		if strings.HasPrefix(line, "## Flow") {
			break
		}
		if m := reRegen.FindStringSubmatch(line); m != nil {
			r, _ := strconv.ParseFloat(m[2], 64)
			g, _ := strconv.ParseFloat(m[3], 64)
			want[m[1]] = [2]float64{r, g}
		}
	}
	if len(want) != NChars {
		t.Fatalf("design.md's regeneration table has %d rows, want %d", len(want), NChars)
	}
	for i := range All() {
		c := &All()[i]
		w, ok := want[c.Name]
		if !ok || c.Regen != w[0] || c.RegenLvl != w[1] {
			t.Errorf("%s: regeneration %v +%v, design.md %v", c.Name, c.Regen, c.RegenLvl, w)
		}
	}
	if m := Get(CharManager); m.RegenAt(5) != 6.0+4*0.6 {
		t.Errorf("主管 at level 5: %v", m.RegenAt(5))
	}
}
