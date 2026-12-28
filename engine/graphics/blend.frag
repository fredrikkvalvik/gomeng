#version 330

// The shader blends pixels itself, because the filter of a graphics card also reads pixels
// next to a picture, and leaves gaps between quads that touch.

in vec2 source;    // the place in the texture
in vec4 color;     // the tint
in vec4 distances; // to the left, top, right and bottom of the picture, see Corner
flat in float how; // see Blending

uniform sampler2D image;

out vec4 result;

vec4 pixel(vec2 p) { return texelFetch(image, ivec2(floor(p)), 0); }

// read returns the color at p, blended from the four closest pixels of the picture
// between low and high.
vec4 read(vec2 p, vec2 low, vec2 high) {
	p = clamp(p, low + 0.5, high - 0.5);
	vec2 a = floor(p - 0.5) + 0.5;
	vec2 b = min(a + 1.0, high - 0.5);
	vec2 part = p - a;
	vec4 top = mix(pixel(a), pixel(vec2(b.x, a.y)), part.x);
	vec4 bottom = mix(pixel(vec2(a.x, b.y)), pixel(b), part.x);
	return mix(top, bottom, part.y);
}

void main() {
	vec4 joined = step(vec4(8192.0), distances); // the picture goes on in another quad
	vec4 sides = distances - joined * 16384.0;
	vec2 low = floor(source - sides.xy + 0.5);
	vec2 high = floor(source + sides.zw + 0.5);
	vec2 across = dFdx(source), down = dFdy(source);

	if (how == 2.0) { // Copied
		result = pixel(clamp(source, low + 0.5, high - 0.5)) * color;
		return;
	}
	vec2 size = abs(across) + abs(down); // of a pixel of the target

	// How much of this pixel is inside of the picture.
	vec4 inside = max(clamp(sides / size.xyxy + 0.5, 0.0, 1.0), joined);
	vec4 tint = color * inside.x * inside.y * inside.z * inside.w;

	if (max(size.x, size.y) <= 1.5) {
		// Kept: blend only over one pixel of the target, where two of the picture meet.
		vec2 seam = floor(source + 0.5);
		vec2 kept = seam + clamp((source - seam) / size, -0.5, 0.5);
		result = read(mix(source, kept, how), low, high) * tint;
		return;
	}
	// The picture is made smaller, so many of its pixels fall in this one.
	vec4 sum = vec4(0.0);
	for (int y = 0; y < 4; y++) {
		for (int x = 0; x < 4; x++) {
			vec2 at = source + across * ((float(x) + 0.5) / 4.0 - 0.5) + down * ((float(y) + 0.5) / 4.0 - 0.5);
			sum += read(at, low, high);
		}
	}
	result = sum / 16.0 * tint;
}
