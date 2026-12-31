// The colors of a picture on a quad, see Corner in target.go. The shader blends pixels
// itself, because the filter of a graphics card also reads pixels next to a picture, and
// leaves gaps between quads that touch.

vec4 pixel(sampler2D image, vec2 p) { return texelFetch(image, ivec2(floor(p)), 0); }

// read returns the color at p, blended from the four closest pixels of the picture
// between low and high.
vec4 read(sampler2D image, vec2 p, vec2 low, vec2 high) {
	p = clamp(p, low + 0.5, high - 0.5);
	vec2 a = floor(p - 0.5) + 0.5;
	vec2 b = min(a + 1.0, high - 0.5);
	vec2 part = p - a;
	vec4 top = mix(pixel(image, a), pixel(image, vec2(b.x, a.y)), part.x);
	vec4 bottom = mix(pixel(image, vec2(a.x, b.y)), pixel(image, b), part.x);
	return mix(top, bottom, part.y);
}

// picture returns the color at a place in the texture. distances go to the left, top,
// right and bottom of the picture, and how is a Blending.
vec4 picture(sampler2D image, vec2 source, vec4 color, vec4 distances, float how) {
	vec4 joined = step(vec4(8192.0), distances); // the picture goes on in another quad
	vec4 sides = distances - joined * 16384.0;
	vec2 low = floor(source - sides.xy + 0.5);
	vec2 high = floor(source + sides.zw + 0.5);
	vec2 across = dFdx(source), down = dFdy(source);

	if (how == 2.0) { // Copied
		return pixel(image, clamp(source, low + 0.5, high - 0.5)) * color;
	}
	vec2 size = abs(across) + abs(down); // of a pixel of the target

	// How much of this pixel is inside of the picture.
	vec4 inside = max(clamp(sides / size.xyxy + 0.5, 0.0, 1.0), joined);
	vec4 tint = color * inside.x * inside.y * inside.z * inside.w;

	if (max(size.x, size.y) <= 1.5) {
		// Kept: blend only over one pixel of the target, where two of the picture meet.
		vec2 seam = floor(source + 0.5);
		vec2 kept = seam + clamp((source - seam) / size, -0.5, 0.5);
		return read(image, mix(source, kept, how), low, high) * tint;
	}
	// The picture is made smaller, so several of its pixels fall in this one: as many places
	// are read, up to 4 in each direction.
	vec2 places = clamp(ceil(vec2(max(abs(across.x), abs(across.y)), max(abs(down.x), abs(down.y)))), 1.0, 4.0);
	vec4 sum = vec4(0.0);
	for (float y = 0.5; y < places.y; y++) {
		for (float x = 0.5; x < places.x; x++) {
			sum += read(image, source + across * (x / places.x - 0.5) + down * (y / places.y - 0.5), low, high);
		}
	}
	return sum / (places.x * places.y) * tint;
}
