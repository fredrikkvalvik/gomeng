#version 330

uniform sampler2D image;
uniform vec2 corner; // of the part that gets the picture
uniform float finer; // how many pixels of the image are one of the target, in each direction

out vec4 result;

void main() {
	ivec2 first = ivec2((gl_FragCoord.xy - 0.5 - corner) * finer);
	if (finer == 1.0) {
		result = texelFetch(image, first, 0);
		return;
	}
	result = (texelFetch(image, first, 0) + texelFetch(image, first + ivec2(1, 0), 0) +
		texelFetch(image, first + ivec2(0, 1), 0) + texelFetch(image, first + ivec2(1, 1), 0)) / 4.0;
}
