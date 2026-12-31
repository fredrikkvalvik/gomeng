in vec3 where;
in vec3 litAt;
flat in vec3 facing;
in vec2 source;
in vec4 color;
in vec4 distances;
flat in float how;
flat in float lifted;

uniform sampler2D image;
uniform float onlyDepth;

out vec4 result;

void main() {
	// Corners are not exactly where they should be, so on a slope the depth is off by a part
	// of what it changes over a pixel.
	float depth = gl_FragCoord.z;
	gl_FragDepth = depth - lifted * (fwidth(depth) * 0.02 + 2e-7);
	vec4 base = picture(image, source, color, distances, how);
	// What can hardly be seen leaves no depth and no shadow.
	if (onlyDepth == 1.0) {
		if (base.a < 0.5) discard;
		result = base;
		return;
	}
	// What glows has light, but covers nothing.
	if (max(max(base.r, base.g), max(base.b, base.a)) < 0.002) discard;
	if (facing != vec3(0.0)) base.rgb *= lightOn(litAt, facing);
	result = fogged(base, where);
}
