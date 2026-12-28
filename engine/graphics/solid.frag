in vec3 where;
in vec3 facing;
in vec2 source;
in vec4 color;
in float takes;

uniform sampler2D image;
uniform float cutoff;    // what is seen less leaves nothing, and what is left is whole; 0 for neither
uniform float onlyDepth; // the color does not count
uniform vec3 toEye;      // for a camera without perspective, else 0

out vec4 result;

void main() {
	vec4 base = color * texture(image, source);
	if (cutoff > 0.0) {
		if (base.a < cutoff) discard;
		base /= base.a;
	}
	if (onlyDepth == 1.0) {
		result = base;
		return;
	}
	if (takes > 0.5) {
		vec3 normal = normalize(facing);
		vec3 seenFrom = toEye == vec3(0.0) ? eye - where : toEye;
		if (dot(normal, seenFrom) < 0.0) normal = -normal; // the back of something thin
		base.rgb *= lightOn(where, normal);
	}
	result = fogged(base, where);
}
