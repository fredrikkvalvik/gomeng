// The light and the fog of a World. Colors are multiplied with light as the eye sees it,
// so with a light of 1 they stay as they are.

uniform vec3 everywhere; // the light that comes from all sides
uniform vec3 toSun;
uniform vec3 sunColor;
uniform mat4 sunSees; // to the shadow map
uniform sampler2D shadows;
uniform float grain; // how large a pixel of the shadow map is in the world

uniform vec3 eye;
uniform vec4 ahead;     // where the camera looks, and 1 if it has no perspective
uniform vec3 fogColor;
uniform vec2 fogReach;  // where the fog begins, and one through how long it grows; 0 for none

// sunny says how much of the sun reaches a place, from 0 to 1.
float sunny(vec3 at, vec3 normal) {
	if (grain == 0.0) return 1.0;
	vec3 p = (sunSees * vec4(at + normal * grain * 2.0, 1.0)).xyz * 0.5 + 0.5;
	vec3 side = min(p, 1.0 - p);
	float edge = min(side.x, side.y);
	if (edge <= 0.0 || p.z >= 1.0) return 1.0;
	vec2 size = vec2(textureSize(shadows, 0));
	vec2 place = p.xy * size - 0.5;
	vec2 first = floor(place), part = place - first;
	// Nine blended samples, from the sixteen pixels that they share.
	float sum = 0.0;
	for (int y = -1; y <= 2; y++) {
		float weightY = y == -1 ? 1.0 - part.y : y == 2 ? part.y : 1.0;
		for (int x = -1; x <= 2; x++) {
			float weightX = x == -1 ? 1.0 - part.x : x == 2 ? part.x : 1.0;
			float closest = texelFetch(shadows, ivec2(first) + ivec2(x, y), 0).r;
			sum += weightX * weightY * step(p.z - 0.0002, closest);
		}
	}
	return mix(1.0, sum / 9.0, clamp(edge * 20.0, 0.0, 1.0)); // they end softly
}

vec3 lightOn(vec3 at, vec3 normal) {
	float facing = max(dot(normal, toSun), 0.0);
	vec3 light = everywhere;
	if (facing > 0.0) light += sunColor * facing * sunny(at, normal);
	return pow(light, vec3(1.0 / 2.2));
}

vec4 fogged(vec4 color, vec3 at) {
	float far = mix(length(at - eye), dot(at - eye, ahead.xyz), ahead.w);
	float thick = clamp((far - fogReach.x) * fogReach.y, 0.0, 1.0);
	return vec4(mix(color.rgb, fogColor * color.a, thick), color.a);
}
