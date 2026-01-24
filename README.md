# Gravity Simulator

An n-body gravity simulation written in Go, visualized with Ebitengine.

## About

This project simulates gravitational interactions between multiple bodies using Newtonian physics. Bodies attract each other based on their masses and distances, producing emergent orbital dynamics.

Built as a learning project to explore Go and computational physics.

## Running

```bash
go run .
```

## How It Works

The simulation uses a the Barnes-Hut Algorithm 0(nlogn) to approximate forces of distant bodies. We iterate through each body, calculating the gravitational force applied onto it by traversing a quadtree, opting to use the center of mass of certain clusters upon passing a specified threshold.

```
F = G * m1 * m2 / r²
```

Forces are accumulated for each body, converted to accelerations, and integrated using Euler's method to update velocities and positions each frame.

## Controls (coming soon...)

| Key | Action |
|-----|--------|
| Space | Pause/resume |
| Up/Down | Adjust time scale |
| R | Reset simulation |

## Roadmap

- [x] Basic n-body simulation
- [x] Ebitengine rendering
- [x] Barnes-Hut algorithm (O(n log n) optimization)
- [ ] Quadtree visualization
- [ ] User controlled body Creation
- [ ] 3D support

## Resources

- [Barnes-Hut Algorithm](https://arborjs.org/docs/barnes-hut) — visual explanation of the optimization I plan to implement
- [Ebitengine](https://ebitengine.org/) — the 2D game library used for rendering

## License

MIT
