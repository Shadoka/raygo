package lighting

import (
	gomath "math"
	g "raygo/geometry"
	"raygo/math"
	"testing"

	"gotest.tools/v3/assert"
)

func TestLightingEyeBetweenLightAndSurface(t *testing.T) {
	s := g.CreateSphere()
	s.CalculateInverseTransform()
	eyev := math.CreateVector(0.0, 0.0, -1.0)
	normalv := math.CreateVector(0.0, 0.0, -1.0)
	m := g.DefaultMaterial()
	p := math.CreatePoint(0.0, 0.0, 0.0)
	light := CreateLight(math.CreatePoint(0.0, 0.0, -10.0), math.CreateColor(1.0, 1.0, 1.0))
	expected := math.CreateColor(1.9, 1.9, 1.9)

	precomp := g.IntersectionComputations{
		IntersectionAt: 0,
		Object:         s,
		Point:          math.Point{},
		Eyev:           eyev,
		Normalv:        normalv,
		Reflectv:       math.Vector{},
		Inside:         false,
		OverPoint:      math.Point{},
		UnderPoint:     math.Point{},
		N1:             0,
		N2:             0,
		U:              0,
		V:              0,
	}

	actual := PhongLighting(m, light, p, false, precomp)

	assert.Assert(t, expected.Equals(actual))
}

func TestLightingEyeOffsetBetweenLightAndSurface(t *testing.T) {
	s := g.CreateSphere()
	s.CalculateInverseTransform()
	eyev := math.CreateVector(0.0, gomath.Sqrt(2)/2, -gomath.Sqrt(2)/2)
	normalv := math.CreateVector(0.0, 0.0, -1.0)
	m := g.DefaultMaterial()
	p := math.CreatePoint(0.0, 0.0, 0.0)
	light := CreateLight(math.CreatePoint(0.0, 0.0, -10.0), math.CreateColor(1.0, 1.0, 1.0))
	expected := math.CreateColor(1.0, 1.0, 1.0)

	precomp := g.IntersectionComputations{
		IntersectionAt: 0,
		Object:         s,
		Point:          math.Point{},
		Eyev:           eyev,
		Normalv:        normalv,
		Reflectv:       math.Vector{},
		Inside:         false,
		OverPoint:      math.Point{},
		UnderPoint:     math.Point{},
		N1:             0,
		N2:             0,
		U:              0,
		V:              0,
	}

	assert.Assert(t, expected.Equals(PhongLighting(m, light, p, false, precomp)))
}

func TestLightingEyeBetweenLightOffsetAndSurface(t *testing.T) {
	s := g.CreateSphere()
	s.CalculateInverseTransform()
	eyev := math.CreateVector(0.0, 0.0, -1.0)
	normalv := math.CreateVector(0.0, 0.0, -1.0)
	m := g.DefaultMaterial()
	p := math.CreatePoint(0.0, 0.0, 0.0)
	light := CreateLight(math.CreatePoint(0.0, 10.0, -10.0), math.CreateColor(1.0, 1.0, 1.0))
	expected := math.CreateColor(0.7364, 0.7364, 0.7364)

	precomp := g.IntersectionComputations{
		IntersectionAt: 0,
		Object:         s,
		Point:          math.Point{},
		Eyev:           eyev,
		Normalv:        normalv,
		Reflectv:       math.Vector{},
		Inside:         false,
		OverPoint:      math.Point{},
		UnderPoint:     math.Point{},
		N1:             0,
		N2:             0,
		U:              0,
		V:              0,
	}

	assert.Assert(t, expected.Equals(PhongLighting(m, light, p, false, precomp)))
}

func TestLightingEyeInReflectionVector(t *testing.T) {
	s := g.CreateSphere()
	s.CalculateInverseTransform()
	eyev := math.CreateVector(0.0, -gomath.Sqrt(2)/2, -gomath.Sqrt(2)/2)
	normalv := math.CreateVector(0.0, 0.0, -1.0)
	m := g.DefaultMaterial()
	p := math.CreatePoint(0.0, 0.0, 0.0)
	light := CreateLight(math.CreatePoint(0.0, 10.0, -10.0), math.CreateColor(1.0, 1.0, 1.0))
	expected := math.CreateColor(1.6364, 1.6364, 1.6364)

	precomp := g.IntersectionComputations{
		IntersectionAt: 0,
		Object:         s,
		Point:          math.Point{},
		Eyev:           eyev,
		Normalv:        normalv,
		Reflectv:       math.Vector{},
		Inside:         false,
		OverPoint:      math.Point{},
		UnderPoint:     math.Point{},
		N1:             0,
		N2:             0,
		U:              0,
		V:              0,
	}

	assert.Assert(t, expected.Equals(PhongLighting(m, light, p, false, precomp)))
}

func TestLightingLightBehindSurface(t *testing.T) {
	s := g.CreateSphere()
	s.CalculateInverseTransform()
	eyev := math.CreateVector(0.0, 0.0, -1.0)
	normalv := math.CreateVector(0.0, 0.0, -1.0)
	m := g.DefaultMaterial()
	p := math.CreatePoint(0.0, 0.0, 0.0)
	light := CreateLight(math.CreatePoint(0.0, 10.0, 10.0), math.CreateColor(1.0, 1.0, 1.0))
	expected := math.CreateColor(0.1, 0.1, 0.1)

	precomp := g.IntersectionComputations{
		IntersectionAt: 0,
		Object:         s,
		Point:          math.Point{},
		Eyev:           eyev,
		Normalv:        normalv,
		Reflectv:       math.Vector{},
		Inside:         false,
		OverPoint:      math.Point{},
		UnderPoint:     math.Point{},
		N1:             0,
		N2:             0,
		U:              0,
		V:              0,
	}

	assert.Assert(t, expected.Equals(PhongLighting(m, light, p, false, precomp)))
}

func TestLightingEyeBetweenLightAndSurfaceShadow(t *testing.T) {
	s := g.CreateSphere()
	s.CalculateInverseTransform()
	eyev := math.CreateVector(0.0, 0.0, -1.0)
	normalv := math.CreateVector(0.0, 0.0, -1.0)
	m := g.DefaultMaterial()
	p := math.CreatePoint(0.0, 0.0, 0.0)
	light := CreateLight(math.CreatePoint(0.0, 0.0, -10.0), math.CreateColor(1.0, 1.0, 1.0))
	expected := math.CreateColor(0.1, 0.1, 0.1)

	precomp := g.IntersectionComputations{
		IntersectionAt: 0,
		Object:         s,
		Point:          math.Point{},
		Eyev:           eyev,
		Normalv:        normalv,
		Reflectv:       math.Vector{},
		Inside:         false,
		OverPoint:      math.Point{},
		UnderPoint:     math.Point{},
		N1:             0,
		N2:             0,
		U:              0,
		V:              0,
	}

	actual := PhongLighting(m, light, p, true, precomp)

	assert.Assert(t, expected.Equals(actual))
}

func TestMaterialWithPattern(t *testing.T) {
	s := g.CreateSphere()
	s.CalculateInverseTransform()
	white := math.CreateColor(1.0, 1.0, 1.0)
	black := math.CreateColor(0.0, 0.0, 0.0)
	p := g.CreateStripePattern(white, black)
	p.CalculateInverseTransform()
	m := g.DefaultMaterial()
	m.SetPattern(p)
	m.SetAmbient(1.0)
	m.SetDiffuse(0.0)
	m.SetSpecular(0.0)

	eyev := math.CreateVector(0.0, 0.0, -1.0)
	normalv := math.CreateVector(0.0, 0.0, -1.0)
	light := CreateLight(math.CreatePoint(0.0, 0.0, -10.0), math.CreateColor(1.0, 1.0, 1.0))

	precomp := g.IntersectionComputations{
		IntersectionAt: 0,
		Object:         s,
		Point:          math.Point{},
		Eyev:           eyev,
		Normalv:        normalv,
		Reflectv:       math.Vector{},
		Inside:         false,
		OverPoint:      math.Point{},
		UnderPoint:     math.Point{},
		N1:             0,
		N2:             0,
		U:              0,
		V:              0,
	}

	c1 := PhongLighting(m, light, math.CreatePoint(0.9, 0.0, 0.0), false, precomp)
	c2 := PhongLighting(m, light, math.CreatePoint(1.1, 0.0, 0.0), false, precomp)

	assert.Assert(t, white.Equals(c1))
	assert.Assert(t, black.Equals(c2))
}
