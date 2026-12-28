#version 330

// See flatVertex in world.go.
layout(location = 0) in vec3 at;
layout(location = 1) in vec3 lightAt;
layout(location = 2) in vec3 normal;
layout(location = 3) in vec2 from;
layout(location = 4) in vec4 tint;
layout(location = 5) in vec4 sides;
layout(location = 6) in float blending;
layout(location = 7) in float above;

uniform mat4 view;

out vec3 where;
out vec3 litAt;
flat out vec3 facing; // 0 for what takes no light
out vec2 source;
out vec4 color;
out vec4 distances;
flat out float how;
flat out float lifted;

void main() {
	where = at;
	litAt = lightAt;
	facing = normal;
	source = from;
	color = tint;
	distances = sides;
	how = blending;
	lifted = above;
	gl_Position = view * vec4(at, 1.0);
}
