// SPDX-License-Identifier: GPL-3.0-or-later
// Shows the Underslop's pictures. The game makes every shape and colour
// (internal/underslop/paint.go); this only hands them to the graphics chip.
"use strict";

const HOMES = 8;
// Where things are in the game's list for a picture (view in page/wasm/main.go),
// counted in fours of bytes.
const AT = { matrix: 0, air: 16, moving: 19, front: 21, slops: 23, homes: 25, homeAt: 26, homeColour: 26 + 4 * HOMES, worlds: 26 + 7 * HOMES };

const CORNERS = `
attribute vec3 place;
attribute vec4 paint;
uniform mat4 matrix;
uniform vec3 from;
uniform bool flat_;
varying vec4 colour;
varying vec3 at, block;
void main() {
  colour = paint;
  block = (place + vec3(0.37, 0.41, 0.37)) / vec3(16.0, 16.0, 8.0);
  at = place + from;
  gl_Position = flat_ ? vec4(place.xy, 0.0, 1.0) : matrix * vec4(at, 1.0);
}`;

// The map takes on the colours of the slops that live there, strongest near
// their homes, in two flat steps. Big blocks of a slightly darker tone give bare
// walls and floors something to judge distance and speed by. Far things fade into
// the air.
const DOTS = `
precision mediump float;
precision mediump int;
#ifdef GL_FRAGMENT_PRECISION_HIGH
#define FINE highp
#else
#define FINE mediump
#endif
uniform bool flat_, map;
uniform vec3 air;
uniform int homes;
uniform FINE vec4 homeAt[${HOMES}];
uniform vec3 homeColour[${HOMES}];
varying vec4 colour;
varying FINE vec3 at, block;
void main() {
  if (flat_) { gl_FragColor = colour; return; }
  vec3 c = colour.rgb;
  FINE float far = length(at);
  if (map) {
    float most = 0.0;
    vec3 near = c;
    for (int i = 0; i < ${HOMES}; i++) {
      if (i >= homes) break;
      FINE vec3 d = at - homeAt[i].xyz;
      d.z *= 1.6;
      FINE float k = length(d) / homeAt[i].w;
      float s = 0.5 * (1.0 - smoothstep(0.5, 0.52, k)) + 0.5 * (1.0 - smoothstep(0.98, 1.0, k));
      if (s > most) { most = s; near = homeColour[i]; }
    }
    c = mix(c, near, most * 0.6);
    FINE vec3 b = floor(block);
    c *= 1.0 - 0.07 * mod(b.x + b.y + b.z, 2.0);
  }
  c *= map ? colour.a : 0.4 + 0.7 * colour.a; // What slops have with them is lit like they are.
  gl_FragColor = vec4(mix(c, air, (map ? 0.85 : 0.6) * smoothstep(30.0, 320.0, far)), 1.0);
}`;

// Slops are models (internal/underslop/models.go). Each is drawn twice: once a
// little bigger in black with only its far side showing, which leaves a dark edge
// round it, and once in its colour. They're lit from every side with a bright rim,
// their eyes shine, and they fade into the air much less than the map does.
const SLOP_CORNERS = `
attribute vec3 place;
attribute vec4 outward, facing;
uniform mat4 matrix;
uniform vec4 turn[3];
uniform vec2 flap;
uniform vec3 slop, air;
uniform float lit, thick;
uniform bool edge;
varying vec3 colour, normal, at;
varying float shine;
vec3 turned(vec3 v) { return vec3(dot(turn[0].xyz, v), dot(turn[1].xyz, v), dot(turn[2].xyz, v)); }
void main() {
  vec3 p = place;
  p.z += flap.x * max(0.0, abs(p.y) - flap.y);
  at = vec3(dot(turn[0], vec4(p, 1.0)), dot(turn[1], vec4(p, 1.0)), dot(turn[2], vec4(p, 1.0)));
  float far = length(at);
  float tone = outward.w;
  normal = normalize(turned(facing.xyz));
  if (edge) at += normalize(turned(outward.xyz)) * (0.05 + 0.0035 * far) * thick;
  float light = normal.z > 0.3 ? 0.8 + 0.2 * normal.z - 0.1 * abs(normal.x) : normal.z < -0.3 ? 0.62 : 0.84 + 0.13 * normal.x - 0.07 * normal.y;
  shine = 0.0;
  colour = slop * facing.w / 100.0 * (0.35 + 0.75 * light);
  if (tone > 0.5) colour = vec3(0.05, 0.03, 0.07);
  if (tone > 1.5) colour = mix(vec3(1.0, 0.98, 0.88), slop, 0.12) * (0.4 + 0.65 * light);
  if (tone > 2.5) { colour = vec3(1.0, 1.0, 0.82); shine = 1.0; }
  if (tone > 3.5) { colour = vec3(0.02); shine = 1.0; }
  colour = mix(colour, vec3(1.0), lit);
  gl_Position = matrix * vec4(at, 1.0);
}`;
const SLOP_DOTS = `
precision mediump float;
uniform bool edge;
uniform vec3 air;
varying vec3 colour, normal, at;
varying float shine;
void main() {
  float far = length(at);
  if (edge) { gl_FragColor = vec4(mix(vec3(0.03, 0.03, 0.05), air, 0.3 * smoothstep(60.0, 320.0, far)), 1.0); return; }
  float side = 1.0 - abs(dot(normalize(normal), normalize(at)));
  vec3 c = colour + (1.0 - shine) * 0.35 * side * side * side;
  gl_FragColor = vec4(mix(c, air, 0.3 * (1.0 - shine) * smoothstep(60.0, 320.0, far)), 1.0);
}`;
const POSE = 19; // Numbers in each slop's pose.

// makePainter gives what draws on a canvas, or nothing if the browser can't.
function makePainter(canvas) {
  const gl = canvas.getContext("webgl", { alpha: false, antialias: true, powerPreference: "high-performance" });
  if (!gl) return null;
  let program, spot, moving, front, maps, slops, slopSpot, models; // All lost if the graphics chip is reset.

  function begin() {
    const part = (kind, words) => {
      const s = gl.createShader(kind);
      gl.shaderSource(s, words);
      gl.compileShader(s);
      if (!gl.getShaderParameter(s, gl.COMPILE_STATUS) && !gl.isContextLost()) throw new Error(gl.getShaderInfoLog(s));
      return s;
    };
    const make = (corners, dots, takes, needs) => {
      const made = gl.createProgram(), spots = {};
      gl.attachShader(made, part(gl.VERTEX_SHADER, corners));
      gl.attachShader(made, part(gl.FRAGMENT_SHADER, dots));
      takes.forEach((name, n) => gl.bindAttribLocation(made, n, name));
      gl.linkProgram(made);
      if (!gl.getProgramParameter(made, gl.LINK_STATUS) && !gl.isContextLost()) throw new Error(gl.getProgramInfoLog(made));
      for (const name of needs) spots[name] = gl.getUniformLocation(made, name);
      return [made, spots];
    };
    [program, spot] = make(CORNERS, DOTS, ["place", "paint"], ["matrix", "from", "flat_", "map", "air", "homes", "homeAt", "homeColour"]);
    [slops, slopSpot] = make(SLOP_CORNERS, SLOP_DOTS, ["place", "outward", "facing"], ["matrix", "turn", "flap", "slop", "air", "lit", "edge", "thick"]);
    models = new Map();
    gl.enableVertexAttribArray(0);
    gl.enableVertexAttribArray(1);
    gl.enable(gl.CULL_FACE);
    gl.blendFunc(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA);
    moving = gl.createBuffer();
    front = gl.createBuffer();
    maps = new Map();
  }
  begin();
  canvas.addEventListener("webglcontextlost", (e) => e.preventDefault());
  canvas.addEventListener("webglcontextrestored", begin);

  // Each corner is three numbers for its place and four bytes of colour.
  function triangles(buffer, count) {
    if (!count) return;
    gl.bindBuffer(gl.ARRAY_BUFFER, buffer);
    gl.vertexAttribPointer(0, 3, gl.FLOAT, false, 16, 0);
    gl.vertexAttribPointer(1, 4, gl.UNSIGNED_BYTE, true, 16, 12);
    gl.drawArrays(gl.TRIANGLES, 0, count);
  }
  function fill(buffer, memory, at, count, use) {
    gl.bindBuffer(gl.ARRAY_BUFFER, buffer);
    gl.bufferData(gl.ARRAY_BUFFER, new Uint8Array(memory, at, count * 16), use);
  }

  // drawSlops draws every slop there's a pose for.
  function drawSlops(poses, matrix, air, thick) {
    gl.useProgram(slops);
    gl.uniform1f(slopSpot.thick, thick);
    gl.uniformMatrix4fv(slopSpot.matrix, false, matrix);
    gl.uniform3fv(slopSpot.air, air);
    gl.enableVertexAttribArray(2);
    for (const p of poses) {
      const { buffer, count } = models.get(p.model);
      gl.bindBuffer(gl.ARRAY_BUFFER, buffer);
      gl.vertexAttribPointer(0, 3, gl.FLOAT, false, 20, 0);
      gl.vertexAttribPointer(1, 4, gl.BYTE, false, 20, 12);
      gl.vertexAttribPointer(2, 4, gl.BYTE, false, 20, 16);
      gl.uniform4fv(slopSpot.turn, p.all.subarray(1, 13));
      gl.uniform2fv(slopSpot.flap, p.all.subarray(13, 15));
      gl.uniform3fv(slopSpot.slop, p.all.subarray(15, 18));
      gl.uniform1f(slopSpot.lit, p.all[18]);
      gl.uniform1i(slopSpot.edge, 1);
      gl.cullFace(gl.FRONT);
      gl.drawArrays(gl.TRIANGLES, 0, count);
      gl.uniform1i(slopSpot.edge, 0);
      gl.cullFace(gl.BACK);
      gl.drawArrays(gl.TRIANGLES, 0, count);
    }
    gl.disableVertexAttribArray(2);
    gl.useProgram(program);
  }

  return {
    // draw shows the picture whose list is at a place in the game's memory.
    // Again gives the memory anew, since it can move while a map is made. Thick is
    // how thick the slops' dark edges are, against a go's.
    draw(memory, at, again, thick = 1) {
      if (gl.isContextLost()) return;
      const whole = new Int32Array(memory, at, AT.worlds + 1), part = new Float32Array(memory, at, AT.worlds + 1);
      const several = (from, count) => part.slice(from, from + count);
      const worlds = [];
      const each = new Int32Array(memory, at + 4 * (AT.worlds + 1), 4 * whole[AT.worlds]);
      const from = new Float32Array(each.buffer, each.byteOffset, each.length);
      for (let i = 0; i < each.length; i += 4) worlds.push({ number: each[i], from: from.slice(i + 1, i + 4) });
      const [movingAt, movingCount, frontAt, frontCount] = whole.slice(AT.moving, AT.moving + 4);
      const [slopsAt, slopsCount] = whole.slice(AT.slops, AT.slops + 2);
      const every = new Float32Array(memory.slice(slopsAt, slopsAt + 4 * POSE * slopsCount)), which = new Int32Array(every.buffer);
      const poses = Array.from({ length: slopsCount }, (_, n) => ({ model: which[n * POSE], all: every.subarray(n * POSE, (n + 1) * POSE) }));
      const matrix = several(AT.matrix, 16), air = several(AT.air, 3), homes = whole[AT.homes];
      const homeAt = several(AT.homeAt, 4 * HOMES), homeColour = several(AT.homeColour, 3 * HOMES);
      fill(moving, memory, movingAt, movingCount, gl.STREAM_DRAW);
      fill(front, memory, frontAt, frontCount, gl.STREAM_DRAW);

      // A new piece of the map goes to the graphics chip once. Its triangles can
      // move the game's memory, so everything else has been read by now.
      const kept = new Set(worlds.map((w) => w.number));
      for (const [number, has] of maps) if (!kept.has(number)) { gl.deleteBuffer(has.buffer); maps.delete(number); }
      for (const w of worlds) {
        if (maps.has(w.number)) continue;
        const [place, count] = underslop.paint(w.number);
        const buffer = gl.createBuffer();
        fill(buffer, again(), place, count, gl.STATIC_DRAW);
        maps.set(w.number, { buffer, count });
      }

      for (const p of poses) {
        if (models.has(p.model)) continue;
        const [place, count] = underslop.model(p.model);
        const buffer = gl.createBuffer();
        gl.bindBuffer(gl.ARRAY_BUFFER, buffer);
        gl.bufferData(gl.ARRAY_BUFFER, new Uint8Array(again(), place, count * 20), gl.STATIC_DRAW);
        models.set(p.model, { buffer, count });
      }

      gl.viewport(0, 0, canvas.width, canvas.height);
      gl.clearColor(air[0], air[1], air[2], 1);
      gl.clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT);
      gl.enable(gl.DEPTH_TEST);
      gl.disable(gl.BLEND);
      drawSlops(poses, matrix, air, thick);
      gl.uniformMatrix4fv(spot.matrix, false, matrix);
      gl.uniform3fv(spot.air, air);
      gl.uniform1i(spot.homes, homes);
      gl.uniform4fv(spot.homeAt, homeAt);
      gl.uniform3fv(spot.homeColour, homeColour);
      gl.uniform1i(spot.flat_, 0);
      gl.uniform1i(spot.map, 0);
      gl.uniform3f(spot.from, 0, 0, 0);
      triangles(moving, movingCount);
      gl.uniform1i(spot.map, 1);
      for (const w of worlds) {
        const has = maps.get(w.number);
        gl.uniform3fv(spot.from, w.from);
        triangles(has.buffer, has.count);
      }
      gl.uniform1i(spot.flat_, 1);
      gl.disable(gl.DEPTH_TEST);
      gl.disable(gl.CULL_FACE); // These may go round either way.
      gl.enable(gl.BLEND);
      triangles(front, frontCount);
      gl.enable(gl.CULL_FACE);
    },
  };
}
