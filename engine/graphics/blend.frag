in vec2 source;    // the place in the texture
in vec4 color;     // the tint
in vec4 distances; // to the left, top, right and bottom of the picture, see Corner
flat in float how; // see Blending

uniform sampler2D image;

out vec4 result;

void main() { result = picture(image, source, color, distances, how); }
