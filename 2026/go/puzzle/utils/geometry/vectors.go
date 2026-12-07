package geometry

type Vector2D struct {
	DX int
	DY int
}

func (v Vector2D) CrossProduct() Vector2D {
	return Vector2D{
		DX: -v.DY,
		DY: v.DX,
	}
}

type Vector3D struct {
	DX int
	DY int
	DZ int
}
