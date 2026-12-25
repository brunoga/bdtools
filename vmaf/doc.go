// Package vmaf measures a distorted video against its reference, the way
// Netflix's VMAF does. It is a port to Go of libvmaf's integer feature
// extractors, which are VIF at four scales, ADM and motion, and of libvmaf's
// v0.6.1 models. It uses the 1080p model, and the 4K model for pictures
// taller than 1080 lines. The port follows libvmaf's arithmetic step by
// step, so the features and the score are the same as those that libvmaf's
// vmaf tool gives.
//
// The package also measures PSNR and SSIM.
//
// libvmaf is Netflix's, under the BSD+Patent license. A copy of the license
// is in LICENSE.libvmaf.
package vmaf

// Frame is a picture's luma. Y holds W by H samples of BPC bits, from 8 to
// 16, one row after another.
type Frame struct {
	W, H, BPC int
	Y         []uint16
}
