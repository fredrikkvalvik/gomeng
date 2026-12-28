#version 330

// See vertex in submit.go.
layout(location = 0) in vec2 at;
layout(location = 1) in vec2 from;
layout(location = 2) in vec4 tint;
layout(location = 3) in vec4 sides;
layout(location = 4) in float blending;

uniform vec2 size; // of the target

out vec2 source;
out vec4 color;
out vec4 distances;
flat out float how;

void main() {
	source = from;
	color = tint;
	distances = sides;
	how = blending;
	// Not turned over: the first row of the texture is the top of the picture.
	gl_Position = vec4(at / size * 2.0 - 1.0, 0.0, 1.0);
}
