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

The simulation uses a naive O(n²) approach: for each pair of bodies, calculate the gravitational force using Newton's law of universal gravitation:

```
F = G * m1 * m2 / r²
```

Forces are accumulated for each body, converted to accelerations, and integrated using Euler's method to update velocities and positions each frame.

## Controls

| Key | Action |
|-----|--------|
| Space | Pause/resume |
| Up/Down | Adjust time scale |
| R | Reset simulation |

## Roadmap

- [x] Basic n-body simulation
- [x] Ebitengine rendering
- [ ] User controlled body Creation
- [ ] Barnes-Hut algorithm (O(n log n) optimization)
- [ ] Quadtree visualization
- [ ] 3D support

## Resources

- [Barnes-Hut Algorithm](https://arborjs.org/docs/barnes-hut) — visual explanation of the optimization I plan to implement
- [Ebitengine](https://ebitengine.org/) — the 2D game library used for rendering

## License

MIT
