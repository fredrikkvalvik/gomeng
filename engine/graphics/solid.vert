#version 330

// See solidVertex in world.go.
layout(location = 0) in vec3 at;
layout(location = 1) in vec3 normal;
layout(location = 2) in vec2 from;
layout(location = 3) in vec4 tint;
layout(location = 4) in float lit;

uniform mat4 view;
uniform mat4 place;
uniform mat4 turn; // for the normals
uniform vec4 shade;
uniform float light;

out vec3 where;
out vec3 facing;
out vec2 source;
out vec4 color;
out float takes; // light

void main() {
	vec4 world = place * vec4(at, 1.0);
	where = world.xyz;
	facing = mat3(turn) * normal;
	source = from;
	color = tint * shade;
	takes = lit * light;
	gl_Position = view * world;
}
