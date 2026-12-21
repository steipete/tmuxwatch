package zone

import tea "charm.land/bubbletea/v2"

type ZoneInfo struct {
	StartX, StartY int
	EndX, EndY     int
}

func (z *ZoneInfo) InBounds(e tea.MouseMsg) bool {
	if z == nil {
		return false
	}
	mouse := e.Mouse()
	return mouse.X >= z.StartX && mouse.Y >= z.StartY && mouse.X <= z.EndX && mouse.Y <= z.EndY
}
