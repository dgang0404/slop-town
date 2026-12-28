// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// Sound makes a town and checks that it holds together, and that it can be
// saved and opened again. packcheck asks this of a bundle's towns.
func (s TownSetup) Sound(scope Scope, seed int64) error {
	c, err := s.NewCoordinator(scope, seed)
	if err != nil {
		return err
	}
	if err := c.town.Validate(); err != nil {
		return err
	}
	data, err := c.town.Snapshot()
	if err != nil {
		return err
	}
	_, err = RestoreTown(data, scope.WorldID, c.clock)
	return err
}
