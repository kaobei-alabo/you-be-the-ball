package kit

import "fmt"

// wantRoles is how many 社畜 each Role has: 2/2/2/3/2/3 (architecture 8.1).
var wantRoles = [...]int{RoleTank: 2, RoleFighter: 2, RoleAssassin: 2, RoleMarksman: 3, RoleMage: 2, RoleSupport: 3}

// Validate checks the kit as a whole. In M1 it checks the stat table; the
// ability rows join it when they are written (M3, M4).
func Validate() error {
	var roles [len(wantRoles)]int
	names := map[string]bool{}
	melee, needs := 0, 0
	for i, c := range All() {
		switch {
		case int(c.ID) != i:
			return fmt.Errorf("kit: 社畜 %d has id %d", i, c.ID)
		case c.Name == "" || names[c.Name]:
			return fmt.Errorf("kit: 社畜 %d: missing or repeated name %q", i, c.Name)
		case c.HP <= 0 || c.Speed <= 0 || c.Atk.Interval <= 0 || c.Atk.Reach <= 0:
			return fmt.Errorf("kit: %s: missing stats", c.Name)
		case int(c.Role) >= len(roles):
			return fmt.Errorf("kit: %s: unknown role %d", c.Name, c.Role)
		}
		names[c.Name] = true
		roles[c.Role]++
		if c.Melee {
			melee++
		}
		if c.NeedsTeammate {
			needs++
		}
	}
	if roles != wantRoles {
		return fmt.Errorf("kit: roles %v, want %v", roles, wantRoles)
	}
	if melee != 6 || needs != 4 {
		return fmt.Errorf("kit: %d melee and %d needing a teammate, want 6 and 4", melee, needs)
	}
	return nil
}
