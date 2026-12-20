# raygo

raygo is a CPU implemented raytracer with a YAML description interface. The algorithms are based on the book
by Jamis Buck [The Ray Tracer Challenge](http://raytracerchallenge.com/).

Images can be rendered as still images (PNG (default) and PPM) or as GIFs. For GIF rendering you need to
describe an animation in your description.

Below a table of available commands and one example with corresponding YAML description. The rest of this
documentation will be about the elements that you can use in your YAML descriptions.

| Command |  Description  | Example | Mandatory? |
|:-----|:--------|:--------|:--------|
| -f <path>   | Input file | `./raygo -f teapot-scene.yaml` | ✔️ |
| -o <name>   |  Output file name  | `./raygo -f teapot-scene.yaml -o teapot` | ✖️ (default: 'default') |
| --aa   |  Flag to enable antialiasing  | `./raygo -f teapot-scene.yaml -o teapot --png --aa` | ✖️ (default: off) |
| --cpu   |  Flag to enable cpu profiling (creates cpu.pprof)  | `./raygo -f teapot-scene.yaml -o teapot --cpu` | ✖️ (default: off) |
| --st   |  Flag to enforce singlethreaded rendering  | `./raygo -f teapot-scene.yaml -o teapot --st` | ✖️ (default: off) |

Example:

![Teapot GIF](examples/teapot_fixed.gif)

<details>

<summary>YAML to generate this GIF</summary>

```yaml
width: 400
height: 200

colors:
  - name: light_gray
    r: 229
    g: 229
    b: 229
  - name: black
    r: 0
    g: 0
    b: 0
  - name: red
    r: 229
    g: 25
    b: 25
  - name: burnt_umber
    r: 110
    g: 38
    b: 14

patterns:
  checker:
    - name: gray_black_pattern
      colorA: light_gray
      colorB: black
      transforms:
        - type: scaling
          x: 0.33
          y: 0.33
          z: 0.33
  stripe:
    - name: umber_red_stripe
      colorA: burnt_umber
      colorB: red

materials:
  - name: ceiling_mat
    pattern: gray_black_pattern
  - name: floor_mat
    pattern: gray_black_pattern
    reflective: 0.3
  - name: wall_mat
    pattern: umber_red_stripe
  - name: teapot_mat
    reflective: 0.0

scene:
  planes:
    - name: floor
      material: floor_mat
    - name: ceiling
      material: ceiling_mat
      transforms:
        - type: translation
          x: 0
          y: 40
          z: 0
    - name: back_wall
      material: wall_mat
      transforms:
        - type: rotation
          x: 90
        - type: translation
          x: 0
          y: 0
          z: -40
    - name: left_wall
      material: wall_mat
      transforms:
        - type: rotation
          x: 90
        - type: rotation
          y: 90
        - type: translation
          x: -40
          y: 0
          z: 0
    - name: right_wall
      material: wall_mat
      transforms:
        - type: rotation
          x: 90
        - type: rotation
          y: 90
        - type: translation
          x: 40
          y: 0
          z: 0
    - name: front_wall
      material: wall_mat
      transforms:
        - type: rotation
          x: 90
        - type: translation
          x: 0
          y: 0
          z: 40
  objects:
    - name: teapot
      file: resources/teapot_high.obj
      material: teapot_mat
      transforms:
        - type: rotation
          x: -90

light:
  p:
    x: -3
    y: 30
    z: -20
  intensity:
    r: 255
    g: 255
    b: 255

camera:
  from:
    x: 0
    y: 25
    z: -30
  lookAt: teapot
  up:
    x: 0
    y: 1
    z: 0
  animation:
    degrees: 360
    timeSec: 5
    fps: 24
```
</details>

## General information

### Named and unnamed entities

There are some entities that can either be used directly (as in: define them where they are needed) or via
a named version of that entity. The named version has the advantage of being reusable and being given a
hopefully descriptive name.

Those entities are:
* Colors
* Transforms

It is syntactically not forbidden to define both in a containing entity. Consider for example following yaml:
```yaml
width: 400
height: 200

colors:
  - name: light_gray
    r: 229
    g: 229
    b: 229

materials:
  - name: example_mat
    color: light_gray
    rawColor:
      r: 0
      g: 0
      b: 0
```

That is a valid material. The **named version always takes precedence** over non-named versions.
This also holds true for transformations.

### Order of transformations

Transformations are defined in lists. Those transformations are applied from top to bottom.

Assume we have an object that we want to scale and then translate. If we apply the transformations in the
wrong order then we scale the translation as well and move the object too far.

![Correct transformation](examples/tf_correct.png)

<details>

<summary>YAML for correct order</summary>

```yaml
width: 400
height: 200

scene:
  cubes:
    - name: example
      transforms:
        - type: scaling
          x: 5
          y: 5
          z: 5
        - type: translation
          x: 3

camera:
  from:
    x: 0
    y: 10
    z: -20
  to:
    x: 0
    y: 0
    z: 0
  up:
    x: 0
    y: 1
    z: 0

light:
  p:
    x: 0
    y: 30
    z: -20
  intensity:
    r: 255
    g: 255
    b: 255
```
</details>

![Incorrect transformation](examples/tf_incorrect.png)

<details>

<summary>YAML for incorrect order</summary>

```yaml
width: 400
height: 200

scene:
  cubes:
    - name: example
      transforms:
        - type: translation
          x: 3
        - type: scaling
          x: 5
          y: 5
          z: 5

camera:
  from:
    x: 0
    y: 10
    z: -20
  to:
    x: 0
    y: 0
    z: 0
  up:
    x: 0
    y: 1
    z: 0

light:
  p:
    x: 0
    y: 30
    z: -20
  intensity:
    r: 255
    g: 255
    b: 255
```
</details>

### Antialiasing

Raygo supports antialiasing via supersampling. This method casts a lot more rays and
takes a little bit more than twice as long on my system.

Example for no antialiasing:

![No antialiasing](examples/teapot_no_aa_fixed.png)

Example with antialiasing turned on:

![With antialiasing](examples/teapot_aa_fixed.png)

### Texture mapping

Raygo has support for basic texture UV mapping. It is currently only implemented for spheres and cubes.

![Spherical texture mapping](examples/sphere-texture.png)

<details>

<summary>YAML for spherical texture mapping</summary>

```yaml
width: 1920
height: 1080

materials:
  - name: wood
    texture: wood_floor.jpeg

scene:
  spheres:
    - name: example
      material: wood
      transforms:
        - type: scaling
          x: 5
          y: 5
          z: 5

camera:
  from:
    x: 0
    y: 10
    z: -20
  to:
    x: 0
    y: 0
    z: 0
  up:
    x: 0
    y: 1
    z: 0

light:
  p:
    x: 0
    y: 30
    z: -20
  intensity:
    r: 255
    g: 255
    b: 255
```
</details>

![Cubical texture mapping](examples/cube-texture.png)

You can also apply cube maps to the cube object. You simple have to annotate the texture as such in the yaml.
See the commented out line in the example.

<details>

<summary>YAML for cubical texture mapping</summary>

```yaml
width: 1920
height: 1080

materials:
  - name: wood
    texture:
      file: wood_floor.jpeg
#     cubemap: true

scene:
  cubes:
    - name: example
      material: wood
      transforms:
        - type: scaling
          x: 5
          y: 5
          z: 5

camera:
  from:
    x: 10
    y: 10
    z: -20
  to:
    x: 0
    y: 0
    z: 0
  up:
    x: 0
    y: 1
    z: 0

light:
  p:
    x: 0
    y: 30
    z: -20
  intensity:
    r: 255
    g: 255
    b: 255
```
</details>

### Calculation of inverse transforms

To prevent a race condition when rendering scenes multithreaded all shapes and patterns need to have their
inverse transforms calculated before rendering starts.

The alternative would be using a mutex to access the cached inverse which incurs a hefty performance penalty.

Shapes, patterns and world structs all have a method `CalculateInverseTransform` that precalculates the
inverse transforms.

## Printing OBJ information

To get information about the contents of an obj file you can call raygo with an obj file as input.

```
./raygo -f resources/teapot_high.obj
```

This gives following information:

```
Vertices: 3241
Faces(root): 0
Normals: 3242
Groups: 1
Bounds:
        Min: (-15, -10, 0)
        Max: (17.17, 10, 15.75)
```
