# Changelog

All notable changes to this project are documented here. The format is based
on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

## [0.25.1] - 2026-12-26

### Fixed

- An AAC track with priming now has a "roll" sample group in an MP4 file,
  as ffmpeg writes it. Apple's players use the priming in the edit list
  only when that group is there. Without it, they drop a delay of their
  own, and the sound plays about 48 ms early. Version 0.25.0 wrote the
  edit list but not the group.

## [0.25.0] - 2026-12-25

### Added

- `mkv.Track` has a new field, `Priming`, for the samples that an audio
  encoder puts at the start of a track and that players must drop. The MP4
  muxer writes it in the track's edit list, where Apple's players look for
  it. Without it, they guess a delay of their own, and the sound plays
  early. A program that muxes the output of package `aac` sets it to
  `aac.Delay`. bdtools itself drops the delay from its input instead, so
  its files do not change.
- The hardware encoders and decoders are a public package,
  `github.com/brunoga/bdtools/gpu`. It was `internal/gpu`.

### Fixed

- When no noise level makes a frame fit the bit rate, the AAC encoder now
  writes a silent frame instead of returning an error. That has not been
  seen to happen, but an error there would stop a whole export, and a
  silent frame fits every bit rate the encoder allows.
- VideoToolbox encodes on Intel Macs. Their hardware encoders refuse a
  constant quality, and bdtools stopped with an error there. It now falls
  back to an average bit rate, picked from the quantiser and the picture
  size. A new `BitRate` setting in the encoder's configuration asks for an
  average bit rate on every Mac.

## [0.24.0] - 2026-12-25

### Added

- The AC-3 encoder is a public package, `github.com/brunoga/bdtools/ac3`,
  so other Go programs can use it. It was `internal/ac3`.
- The DTS core decoder is a public package, `github.com/brunoga/bdtools/dts`.
  It was `internal/dts`. Its speaker constants now have a type, `dts.Speaker`.
- The resampler is a public package, `github.com/brunoga/bdtools/resample`.
  It was `internal/resample`. `resample.New` now returns an error for a rate
  that is not positive, or for two rates with no small common ratio.
- The MPEG-2 decoder is a public package, `github.com/brunoga/bdtools/mpeg2`.
  It was `internal/mpeg2`.
- The VC-1 decoder is a public package, `github.com/brunoga/bdtools/vc1`.
  It was `internal/vc1`. `vc1.SplitFrames` is new, and splits an elementary
  stream into the access units that `Decode` takes.
- The HEVC decoder and encoder are a public package,
  `github.com/brunoga/bdtools/hevc`. It was `internal/hevc`.
- The AAC encoder and decoder are a public package,
  `github.com/brunoga/bdtools/aac`. It was `internal/aac`. The decoder's `SBR`
  field is now a method, `SBR()`, so callers cannot change it.
- The AV1 encoder has a public package, `github.com/brunoga/bdtools/av1`.
  The encoder stays in `internal/av1`, whose names follow the AV1
  specification, and the new package is its API. `Encode` and `Flush` return
  the temporal units as byte slices.
- The HDR10 and HDR10+ metadata package is public,
  `github.com/brunoga/bdtools/hdr`. It was `internal/hdr`.
- The Matroska muxer and reader are a public package,
  `github.com/brunoga/bdtools/mkv`. It was `internal/mkv`.
- The MP4 and QuickTime muxer and reader are a public package,
  `github.com/brunoga/bdtools/mp4`. It was `internal/mp4`.
- The PGS subtitle reader is a public package, `github.com/brunoga/bdtools/pgs`.
  It was `internal/pgs`.
- The Dolby Vision package is public, `github.com/brunoga/bdtools/dovi`. It was
  `internal/dovi`.
- The VMAF, PSNR and SSIM package is public, `github.com/brunoga/bdtools/vmaf`.
  It was `internal/vmaf`.

### Fixed

- The AAC encoder no longer writes frames larger than the format allows.
  After a stretch of silence, the first loud frame could reach 2.6 times
  the limit of 6144 bits a channel. Most players tolerate such a frame,
  but Apple's players stop the sound there. The encoder now raises the
  noise it allows until the frame fits.

## [0.23.0] - 2026-12-14

### Added

- An AAC-LC decoder in Go, `internal/aac`. It decodes every rate and
  channel layout, a program config element's included, and all of the
  LC tools. On ffmpeg's streams, our encoder's and four minutes of real
  broadcast and web streams, its output matches ffmpeg's decoder to
  about 138 dB, which is rounding. HE-AAC's SBR and parametric stereo
  are not decoded yet.
- A Blu-ray 3D image takes a film whose audio is AAC. A disc does not
  carry AAC, so the track is decoded and coded as AC-3 here. Before, the
  conversion stopped with an error. HE-AAC goes to ffmpeg for this.
- A resampler, `internal/resample`, brings audio at any rate to the
  48 kHz that AC-3 and the outputs take. So PCM and DTS at 44.1 kHz are
  coded here now too, where before they went to ffmpeg. It is flat to
  90% of the lower rate's Nyquist frequency and keeps 100 dB under what
  lies past it.

### Fixed

- Audio coded here as AC-3 or AAC started a few milliseconds late when
  the source's audio started with the film: 5.3 ms for AC-3 and 21 ms
  for AAC. The encoder's delay is now skipped at the start, so the coded
  track lines up with its source sample for sample.

## [0.22.0] - 2026-12-11

### Added

- Objects in `--3d-grade`. Some shots can't be put right with the depth
  and screen knobs, because they move the whole picture. Toy Story 2's
  "Walt Disney" sits at the depth of the lake below the castle. Now you
  pause, press paint, drag a box around the thing on the preview, and
  SAM 2.1's tiny model finds it. Points on it and off it correct the
  mask. Track follows it through its shot, and its push moves it nearer
  or farther than the scene around it. Objects are `object` lines in the
  shots file, with their masks in a file beside it, and the conversion
  applies them. In VR you paint by aiming at the screen. The trigger
  clicked puts a point on the object, a drag draws a box around it, and
  the grip puts a point off it. The mask shows in red at the object's
  own depth in both eyes. SAM 2.1 runs in our own Go code on the GPU, in
  half precision, and tracks at about the film's own speed. Its masks
  overlap those of SAM 2's own video predictor by 99.85% or more. Its
  checkpoint (156 MB) is downloaded the first time you paint. See
  docs/grading.md.
- A transport under the screen in VR. It has the cut before, a minute,
  ten seconds and a picture back, play or pause, and the same forward.
  Under them is the film's timeline, with the stretches, the objects and
  the cuts on it. The trigger jumps there, and a drag moves through the
  film.
- `--3d-grade` says when it plays slower than the film. Making a
  picture's 3D, or tracking an object, can take longer than a picture
  lasts. The grader then plays in slow motion and skips nothing, and the
  page, the VR panel and the stream's readout say how many pictures a
  second go out, for example "slow: 18.2 of 24 pictures a second".
- `--3d-text`, which lifts the text laid over the picture in front of the
  scene, as the 3D discs do. Titles, credits over a scene and studio
  logos used to take the depth of whatever they were written over, so
  Toy Story 2's "Walt Disney" sank into the lake below the castle and no
  knob could pull it out. Now PaddleOCR's text detector finds the lines
  of text, running on the GPU from its ONNX model, which is downloaded
  once. A classifier trained on the openings of 98 films then tells
  text laid over the picture from text written on things in it. The
  letters of a line go to the depth around it plus 0.8% of the width,
  which is the discs' median. `auto`, the default, does this in the
  film's first 5 minutes, because the classifier also takes a fifth of
  the text later in a film for titles. `on` does it everywhere and `off`
  nowhere. The detector looks two seconds ahead of the picture being
  made, so a title rises as it appears instead of once the detector is
  sure of it. The letters' mask is grown and blurred by a few pixels, so
  that their edges do not tear the picture behind them. It is also
  `text=` in `--3d-shots`, a titles menu with the `t` key on the grading
  page, and three buttons on the VR panel. A 4K conversion went from 45
  to 38 pictures a second with it on, and the feathered mask costs about
  2 more at 1080p while titles are on screen. See docs/2d-to-3d.md.

### Changed

- The AAC encoder's tables now come from VisualOn's AAC encoder
  (vo-aacenc), which has the Apache License 2.0, instead of FFmpeg, which
  has the LGPL. They are the code books and the scale factor bands of
  ISO/IEC 14496-3, so every value is the same and the encoder's output
  does not change. `internal/aac/gentables`, a Go program, makes the
  file now, and `gentables.py` is gone. See NOTICE.

## [0.21.0] - 2026-11-14

### Added

- `--3d-curve`, a knob for the shots a depth network stacks away. It
  bends the depth within each shot's range by raising its nearness to
  that power, so a curve below 1 brings forward what lies between the
  shot's farthest and nearest points. The case that led to it is Toy
  Story 2's rows of robots seen from below. The disc has them side by
  side, and every network tried stepped them back. At 0.5 the rows come
  to where the disc has them, and the pair's error falls from 3.3 to
  2.6 pixels. The knob is also `curve=` in `--3d-shots` and a third
  slider in `--3d-grade`, with the `,` and `.` keys and the VR panel.
  The default is 1, which leaves the depth as it was.
- A learnt hole filler for 2D-to-3D. `--3d-fill FILE` paints what an
  eye saw nothing of behind a nearer thing's edge with a small network
  (`stereo.InpaintWeights`), in place of the edge the renderer carries
  across. `stereobench -holes DIR` records its training crops from 3D
  discs, `tools/inpainttrain` learns it, and `stereobench -fill FILE`
  scores it. It is an option for now, because the first weights gain
  under a decibel in the holes of our render and cost a conversion half
  its speed, even with its input and corrections made on the GPU beside
  the network. See docs/2d-to-3d.md.
- A manual, in two parts. `docs/grading.md` takes you through grading a
  2D-to-3D conversion by eye, from the page and the headset to the
  shots file and the conversion. `docs/cookbook.md` is the command
  line's common operations, each with a complete command. Both are also
  web pages with pictures of the grading page and the VR panel, in
  `docs/manual/`, generated from the markdown and kept current by a
  test. The binary carries them and so do the release archives.
  `--manual :8080` serves them, `--manual DIR` writes them out, and the
  grading page links them.
- Every control of `--3d-grade`'s page says what it does and when to use
  it when you hover over it. In VR, the panel's foot says it for what
  the cursor is over.
- An icon for bdtools, a disc seen by two eyes (`internal/convert/icon.svg`).
  It is the grading page's favicon and header mark, served at
  `/icon.svg`, and the manual's too.
- `--3d-grade`'s page shows the stream itself above the knobs, as the
  left eye, both eyes or a red-cyan anaglyph. The stream carries a
  readout drawn into both eyes, with the time, the knobs, the stretch
  and the view, for the projector and the headset. A box on the page
  turns it off.
- `--3d-grade` has one page. In a headset's browser over HTTPS, Enter VR
  puts the picture on a screen in VR with the controls on a panel beside
  it, which you point at with the right controller. `/quest` redirects
  there. The server serves over HTTPS on the next port, with a
  certificate of its own making kept in the cache, because a headset's
  browser allows WebXR on a secure page only.
- In VR the page decodes the stream itself (`/stream.raw`, WebCodecs)
  and draws it through WebGL at the film's rate. It asks the headset for
  a 72 Hz display, leaves VR when both grips are held, and reports what
  it sees to the server's log (`POST /api/log`).

### Changed

- The documentation is rewritten in plain prose. Complete sentences,
  the reader addressed, an explanation after each example, in the voice
  of ripgrep's guide and the curl book, with each page kept to one kind
  of document. The command's help, its messages and errors, and the
  grading page's labels, hints and key legend are written the same way.
- Disc images are read by bdtools' own UDF reader (`internal/udf`,
  beside its writer), not golift.io/udf. A file's chain of allocation
  extent descriptors is followed however deep it runs, which the library
  refused for The Bad Guys' feature, and the module has one dependency
  fewer.
- `--3d-grade`'s panel in VR has sliders for the depth and the screen,
  dragged with the trigger held. The picture is shown through mipmaps at
  a higher render scale, and the stream's quantiser is 18, where it was
  20.

## [0.20.0] - 2026-11-13

### Added

- `--3d-grade ADDR` grades a 2D-to-3D conversion by eye: the film is
  converted live as it plays and served as a 3D stream (full side by
  side, H.264 in a transport stream) for the player at the 3D screen,
  with a web page to play, pause, step and seek it, jump between the
  cuts and turn the depth and screen; each turn grades a stretch from
  the last cut, written to `--output` as a `--3d-shots` file for the
  conversion proper. `bdmv.Live` writes a live transport stream;
  `gpu.Config.LowLatency` encodes a picture at a time on NVENC.
- `--3d-grade` serves a headset page too (`/quest`): the stream as a
  fragmented MP4 (`/stream.mp4`, `mp4.Live`) into the browser's media
  source, held at its live edge, shown in VR as a stereo layer, the
  controllers turning the knobs.
- `--3d-reference FILE`, with `--3d-grade`, puts the film's own 3D (a
  side-by-side or over-under file) beside the conversion: the page's
  `disc` button switches the stream to its pair at the same moment,
  `align` finds the offset between the two files by their pictures.
- `--3d-grade` takes a 3D file (side by side or over-under) as its
  input: its left eye is converted and its own pair is the reference,
  on one clock, for the sharpest comparison with the disc.
- `--3d-grade`'s reference has two more views: `mix`, the right eye a
  blend of the disc's and ours (what agrees fuses, what does not doubles
  by the difference), and `diff`, both eyes the difference of the two
  right eyes, grey where they agree.
- `--3d-shots` takes `ramp=SECONDS` on a stretch that begins within a
  shot: its depth and screen ease in from the stretch before's over that
  long. A live grading writes it for a turn made with no cut near.

## [0.19.0] - 2026-11-11

### Added

- `probe.M2TS` probes a bare transport stream (.m2ts, .mts, .ts: a
  Blu-ray clip or an MVC remux on its own, 192- or 188-byte packets)
  from its program tables at the start of the file, so the first piece
  of a download is enough: the streams named as a disc's, a dependent
  view making it 3D in MVC; a read the sample cannot serve is a
  `*MissingDataError` as `probe.Image`'s. `probe.Path` sends those
  extensions to it (#310).
- The depth network's encoder can be learnt from the discs too:
  `tools/depthtrain -head CHECKPOINT -learn blocksN` learns the whole
  head and the encoder's last N blocks, the picture's encoder run on the
  tape (`nn.Tape` gained the encoder's attention, GELU, layer scale,
  split and view ops with their gradients; `depth.Encoder` runs DINOv2
  on any ops as `depth.Head` does) (#305); `-fit fixed` trains against
  the converter's mapping itself (no fit: the network learns to put its
  depth where the mapping expects it), and `-from FILE` with `-head`
  starts from a tail file's weights (#306); `-map W` adds the mapping's
  residual to a fit's at a weight (#307).
- `tools/stereobench` reports the right eye's PSNR over the regions
  where the disc's own match is unsure (glass, reflections, sky), and
  their share of the picture (#309).
- The depth network's head can be learnt from the discs, not just its
  tail: `tools/depthtrain -head CHECKPOINT -learn tail|fusion|head`
  learns the weights named from each sample's window (its picture and
  the seven before it as the network took them, which
  `tools/stereobench -samples DIR -window 8` records beside the sample),
  the frozen encoder run on each frame and the head's temporal modules
  given the frames before as a stream would, with gradients at every
  head weight (`nn.Tape`, the head written once against an ops
  interface); a window starts over where the network's stream does, at
  a cut or a change of the bars; `-keep W` holds the depth to the
  network's own where the disc is unsure and `-hold W` everywhere, in
  the disc's pixels, `-anchor R` pulls the weights back towards the
  checkpoint's, and `-learn fusion3` learns the tail and the third
  fusion block only (#291, #292, #293, #295, #297, #300).

### Changed

- The depth network's whole head (its fusion blocks and temporal
  modules) is built in learnt from 37 official 3D releases, each picture
  with its window, and the depth's mapping re-found for it (`stereo.
  TunedShape` 0.00115 / -0.0082): the made right eye on the benchmark's
  twelve clips 27.35 to 27.63 dB (VMAF 31.1 to 32.0), the glass clips
  28.11 to 28.23 (45.6 to 48.1), the wide set 28.59 to 28.66 (35.4 to
  36.2); Avatar: Fire and Ash 25.83 to 25.65 (31.6 to 29.2), that film
  wanting a shallower mapping than the rest. The binary is 25 MB bigger
  (#302).
- The depth network's built-in tail is learnt anew from 35 official 3D
  releases, fitted to each disc a stretch of pictures at a time instead
  of a picture at a time (`tools/depthtrain -fit stretch`), so its
  depth's scale holds across a shot; its mapping is 0.13% of the width a
  unit (`stereo.TunedShape`). The made right eye on fifty clips of
  twenty-five films held out of training: 28.42 to 28.59 dB, VMAF 34.6
  to 35.4, its jitter 1.15 to 1.03 px; on Gravity's glass clips 27.45 to
  28.11 dB (VMAF 40.9 to 45.6); on the twelve benchmark clips 27.37 to
  27.35 dB (VMAF 30.4 to 31.1).
- `tools/stereobench` measures 3D discs and MVC files directly: a 3D
  source's two views come through `convert.DecodeFrames` as one full
  side-by-side frame, as a side-by-side file's do.

### Fixed

- A data race between the stream's static HDR metadata being set as access
  units are read and the tone mapper reading it on the enhancement layer
  composer's goroutine (#312).
- A Blu-ray image still under AACS is reported as encrypted ("only a
  decrypted disc can be read") instead of "not a transport stream".
- `tools/stereobench` on a disc reads past the first clip of a title
  split into many (a disc's clips each have their own clock), and swaps
  the eyes when the disc says its base view is the right eye, as a
  conversion does.

## [0.18.1] - 2026-11-08

### Changed

- The built-in AV1 encoder's default `--crf` is the source kind's plus 2
  (HD 18, Ultra HD 20, 3D 22): on a minute of a 1080p disc that matches
  the NVENC HEVC default's quality (VMAF 97.95 against 98.14 at crf 16
  and 97.06 at crf 24) at about a quarter less size.

### Fixed

- The built-in AV1 encoder takes `--crf` on SVT-AV1's scale (quantizer
  index four times the CRF): it had NVENC AV1's mapping, which made the
  HD default (16) a quantizer index of 38, a 31 Mbit/s stream at 11 CPU
  seconds a 1080p picture; it is 64 now, the size of SVT-AV1's at the
  same CRF.
- The frame counts reported while converting with `--start`, `--end` or
  `--duration` are the part converted, not the whole title.

### Added

- `--tune vmaf` for the built-in AV1 encoder: the anchors a little
  coarser, the deblocking sharper and, from speed 2, no CDEF on the deep
  frames, for VMAF over PSNR. On the six 240-picture clips, against the
  default (`--tune psnr`): at speed 2 3.7% smaller by VMAF and 0.2% by
  SSIM, 0.6% larger by PSNR-Y and 1.1% by PSNR-YUV, 3.5% less CPU; at
  speed 0 1.7% and 0.3% smaller, 0.2% smaller by PSNR-Y and 0.4% larger
  by PSNR-YUV. The default is unchanged.

## [0.18.0] - 2026-11-08

### Changed

- The AV1 encoder (`--codec av1 --encoder builtin`; not a default)
  against SVT-AV1's preset 4 on six 240-picture 1080p clips (the bench's
  clips are now 240 pictures: at 120 the key frame weighed 1.7 times its
  share; and the five HDR ones also at 1080p 10-bit and at 2160p
  10-bit), by BD-rate: at speed 0 5.0% smaller by PSNR-YUV, 0.1% by
  SSIM, 2.1% larger by VMAF, at 4.3 s a picture (14.7 times preset 4's
  CPU); at speed 2 0.3%, 4.0% and 8.1% larger at 1.72 s (5.8 times; 2.36
  at 0.17.0). At 2160p speed 0 is smaller by every metric. The entries
  below are the steps.
- The AV1 encoder dequantizes with an AVX2 kernel at 8 and 10 bits, the
  same coefficients: about 1% less CPU at speed 2.
- The AV1 encoder's temporal filter takes its weights from a table of
  the exponential (steps of 1/4096 of the scaled error) instead of
  computing one a sample: about 1% less CPU, the six 240-picture clips
  within 0.2% on every metric (smaller).
- The AV1 encoder's 4-point forward ADST and its identity transforms,
  forward and inverse, run as AVX2 kernels too, the same results: about
  0.9% less CPU at speed 2. Every forward and inverse transform of the
  sizes the encoder uses now has a kernel but the 4-point inverse ADST.
- The AV1 encoder's 4-point inverse DCT, and the inverse transforms of
  blocks four wide or four tall, run as AVX2 kernels too, the same
  residuals: about 0.5% less CPU at speed 2.
- The AV1 encoder's 4-point forward DCT, and the forward transforms of
  blocks four wide or four tall, run as AVX2 kernels too (generated by
  `tools/av1txasm`), the same coefficients: about 0.7% less CPU at
  speed 2.
- The AV1 encoder's motion search starts from the enclosing square's
  vector as well. On the six 240-picture clips: at speed 2 1.0% smaller
  by PSNR-YUV, 0.5% by SSIM, 1.5% by VMAF for 4% more CPU; at speed 0
  0.9%, 0.7% and 0.8% smaller for the same CPU.
- The AV1 encoder at speed 2 and above searches loop restoration for
  the key frames, anchors and depth 2 frames alone (the leaves were
  already left out). On the six 240-picture clips at speed 2: 5.1% less
  CPU, 0.3% larger by PSNR-YUV and 0.7% by VMAF, 0.1% smaller by SSIM.
- The AV1 encoder's temporal model, costing a mini-GOP for the second
  time (held, with the one after it), keeps the reference and vector
  each block of its deep frames chose the first time and codes them
  again from the references as they are, without the motion search (a
  search finds the same in 93% of the blocks). On the six 240-picture
  clips: at speed 2 3.4% less CPU, PSNR-YUV and SSIM the same, VMAF 0.3%
  smaller; at speed 0 1.7% less CPU, the metrics within 0.15%.
- The AV1 encoder at speed 2 and above searches an inter frame's
  superblocks at the block depths of the nearest reference's blocks
  there and a step either side (two when that reference is more than
  four pictures away, every depth past sixteen). On the six 240-picture
  clips at speed 2, by BD-rate: 0.2% smaller by PSNR-YUV, SSIM and VMAF
  for 4% less CPU.
- `tools/av1bench -report` reports the points kept alone: a missing one
  is an error, not coded (with the binary at hand, which may not be the
  configuration's).
- The AV1 encoder at speed 2 and above searches its deep inter frames
  (the pyramid's depth 2 and below) as SVT-AV1's preset 4 does its
  non-base frames: the intra modes cut to that set (no angle deltas, no
  PAETH, FILTER_DC alone), the chroma angles off, the transforms the
  largest (no split search), two luma modes coded and one with its
  transform types searched. On the six 240-picture clips at speed 2, by
  BD-rate: 1.3% larger by PSNR-YUV, 1.2% by SSIM, 1.9% by VMAF for 19%
  less CPU.
- The AV1 encoder's temporal model costs a mini-GOP together with the
  one after it, whose frames predict from its anchor: the anchors code
  finer, the leaves coarser at a size. On the six 240-picture clips, by
  BD-rate: at speed 0 2.3% smaller by PSNR-YUV and 0.9% by SSIM, 2.9%
  larger by VMAF; at speed 2 1.7%, 0.3% and 3.3%. A mini-GOP's pictures
  come out one mini-GOP later, and the encoder keeps the sources a frame
  still to come can reference instead of a fixed number (peak memory
  15% more at 1080p).
- `tools/av1bench` takes 10-bit 4:2:0 clips (y4m `C420p10`) as well as
  8-bit ones: the encoder, SVT-AV1 and the scores at the clips' depth.

### Fixed

- The AV1 encoder panicked on 2160p pictures when a motion search
  reached a vector whose difference from its prediction has no class
  (2048 samples or more): such a vector now costs as good as infinite
  and is never chosen.

## [0.17.0] - 2026-11-06

### Added

- `tools/av1lfasm` generates the AV1 encoder's AVX2 loop filter kernel
  (`go generate`).

### Changed

- The AV1 encoder (`--codec av1 --encoder builtin`; not a default)
  against SVT-AV1's preset 4 on the six bench clips, by BD-rate: at speed
  0 0.65% smaller by PSNR-YUV and 0.34% by VMAF, 2.2% larger by SSIM; at
  speed 2 1.9%, 1.3% and 4.2% larger (0.16.0: 8.5%, 5.6% and 11.4%) for
  13% less CPU. The entries below are the steps.
- The test suite runs short (`go test -short`) on pushes and pull
  requests, the full one (with the race detector) nightly and before a
  release: the slow encoder and conversion tests skip under `-short`.
- The AV1 encoder's loop filter filters an edge segment's four lines at
  once with an AVX2 kernel (generated by `tools/av1lfasm`): the deblocking
  (and its level search) 7.5 times faster, about 5% of the CPU at speed 2,
  the streams unchanged.
- The AV1 encoder's interpolation filter choice and deblocking level
  search measure their squared errors with the AVX2 kernel: about 2% less
  CPU at speed 2, the streams unchanged.
- The AV1 encoder picks a candidate's interpolation filter by its
  prediction's squared error and rate (was its SATD, which prefers the
  smooth filters and loses textures: SVT-AV1 picks the sharp ones for 44%
  of its inter blocks, the encoder 1%). At speed 0 0.51% smaller by
  PSNR-YUV, 0.63% by SSIM and 1.27% by VMAF for 3% more CPU; at speed 2
  0.50%, 0.60% and 1.91% for 2%.
- The AV1 encoder keeps the two latest anchors (or key frames) in its
  reference slots: the anchors, which reference only those, had the last
  one alone, the others replaced by the mini-GOP's frames. 1.3% smaller by
  PSNR-YUV, 1.3% by SSIM and 1.4% by VMAF at speed 0 (Free Solo 6.1%),
  1.0%, 1.0% and 0.7% at speed 2.
- At speed 2 the AV1 encoder codes key frames and anchors in two tile
  columns: the mini-GOPs wait on them, and one tile's superblock rows
  keep few cores busy. 1.05 times the pictures a second on the six clips
  (1.06 on 360 pictures), 0.30% larger by PSNR-YUV, 0.27% by SSIM, 0.06%
  by VMAF.
- The AV1 encoder's anchors reference only the earlier anchors and key
  frames (no longer the earlier mini-GOPs' depth 2 frames), as SVT-AV1's
  base layer does: the anchors, coded first and slowest, no longer wait
  on those, so mini-GOPs overlap more: 1.14 times the pictures a second
  on the six clips at speed 2 (1.06 times on 360 pictures), sizes within
  0.06%.
- The AV1 encoder's temporal filter sums its 5x5 windows' squared
  differences by rows then columns and looks its subblocks up by row and
  column: its weighting 2.6 times faster (2% of the CPU at speed 2), the
  streams unchanged.
- At speed 2 the AV1 encoder does not restore (loop restoration) the
  leaves, the frames shown and kept for no other, as SVT-AV1 does from
  its preset 3: 5.2% less CPU, PSNR-YUV and SSIM within 0.03%, 0.33%
  larger by VMAF.
- The AV1 encoder's deblocking level search scans every sixteenth level
  before refining (was every eighth): 1.6% less CPU at speed 2, sizes
  within 0.06% on every metric.
- `bdtools` is built with profile-guided optimization (`cmd/bdtools/default.pgo`,
  a CPU profile of AV1 encodes at speeds 0 and 2 of this release's code,
  which `go build` picks up): an AV1 encode 1.6-2.2% less CPU, the
  streams unchanged.
- The AV1 encoder updates the coefficient contexts after a transform
  block's search without costing its levels again, and takes residuals
  and adds reconstructions with AVX2 kernels: a transform block's search
  6% faster (about 2.5% of the CPU at speed 2), the streams unchanged.
- The AV1 encoder's integer motion search measures 8-bit pictures' SADs
  on 8-bit copies of their luma (VPSADBW), and keeps the motion vectors'
  rates for a whole superblock instead of a block's search: the motion
  search's time down by a fifth (1.5% of the CPU at speed 2), the
  streams unchanged.
- The AV1 encoder finds scene cuts (a picture's luma far from the two
  before it's) and ends a mini-GOP on the picture before one, its
  temporal filters' windows at one: 0.5% smaller by PSNR-YUV, 0.6% by
  SSIM and 0.2% by VMAF at speed 2 on the six clips (1.0%, 1.1%, 0.4% on
  the three with a cut), at the same speed.
- The AV1 encoder scales an inter frame's lambda by its layer, as SVT-AV1
  does: the leaves' 1.4 times, the frames kept for others' 1.18 times.
  0.2% smaller by PSNR-YUV and 0.4% by SSIM, VMAF within 0.1%, and 5-7%
  less CPU (speeds 2 and 0).
- `bdtools` runs Go's collector at GOGC 50 (unless `GOGC` is set): a
  1080p AV1 encode peaks at 3.9 GB (was 5.6), the built-in HEVC encoder at
  2.0 GB (2.5), a 3D disc to side by side HEVC on NVENC at 0.85 GB (0.93),
  each as fast.
- The AV1 encoder's temporal filter keeps its padded picture copies for
  the next filtering instead of leaving them to the collector: a 1080p
  encode peaks at 4.4 GB (was 6.1 GB; 4.8 GB before key frames were
  filtered with 32 pictures and depth 2 frames at all), the streams
  unchanged.
- `tools/av1bench` codes ours at q 90, 115, 140, 165 and 190 by default
  (was 60, 100, 140, 180): five points over SVT-AV1's range of rates.
- The AV1 encoder codes key frames, anchors and depth 2 frames at a
  quantizer step a fraction of the leaves' times the square root of their
  r0 (how little the frames after them take from them), as SVT-AV1 does,
  and filters key frames with the 32 pictures after them (was 6): 4.3%
  smaller by PSNR-YUV, 6.8% by SSIM and 3.0% by VMAF at speed 2 (speed 0
  4.3%, 6.8%, 3.3%), at the same speed.
- The AV1 encoder filters each mini-GOP's depth 2 frame (its middle) with
  the two pictures each side, as SVT-AV1 filters its second layer: 0.7%
  smaller by PSNR-YUV, 0.6% by SSIM and 2.0% by VMAF at speed 2, at the
  same speed (grainier sources most: Children of Men 2.5%).

### Fixed

- The AV1 encoder no longer fails ("index out of range") when the
  transform tree search keeps a split it cut short: a rounding edge (an
  ulp) could let a split whose blocks were not all coded through.
- A source that lost pictures (a damaged disc image, a broken download) no
  longer plays out of step with its sound after the damage: the hole in the
  picture's timestamps is filled with the picture after it, and reported.
  Before, the pictures were packed back to back and the sound, which keeps
  its timestamps, ran late from there on.

## [0.16.0] - 2026-10-30

### Added

- `tools/av1bench` passes `$SVT_PARAMS` to SVT-AV1 (`-svtav1-params`), for
  a variant tagged `svt:PRESET@TAG`.
- `tools/av1bench -memprofile` writes an allocation profile of the run.
- `tools/av1bench -keep` keeps the coded streams beside the results.

### Changed

- The AV1 encoder's speed 1 leaves inter-intra prediction out, as speed 2
  did (0.35-0.84% smaller).
- The AV1 encoder's slower speeds take CDEF's damping from q and the
  temporal model's vectors in whole samples, as the faster ones did
  (2-5% less CPU, the same size or smaller).
- The AV1 encoder's speeds 1 and up search inter blocks' transform trees
  with every transform type, not DCT_DCT alone (0.4-0.7% smaller at speed
  2, 4% more CPU).
- The AV1 encoder's fast speeds code three inter candidates of a block in
  full, not two (0.2-0.45% smaller, 2% more CPU).
- The AV1 encoder's fast speeds (2 and up) use overlapped block motion
  compensation again (0.2-0.3% smaller on every metric, 1.5% more CPU).
- The AV1 encoder still tries splitting a skipped whole block when its
  quarters' motion, each with its own vector, predicts it better (about
  1.5% smaller by PSNR, 2% by SSIM and VMAF, for 8-12% more CPU).
- The AV1 encoder keeps its latest compound predictions of each
  reference, which the compound candidates share, rather than filtering
  them again (about 2% less CPU, the same output).
- The AV1 encoder's directional intra prediction interpolates its rows
  and gathers from the left edge with AVX2 (the same output).
- The AV1 encoder finds a frame's loop filter edges once rather than
  for each level its search tries (the same output).
- The AV1 encoder's CDEF strength search takes a whole 8x8 luma block
  a row at a time with AVX2 (about 2% less CPU, the same output).
- The AV1 encoder keeps its block searches' candidate lists, its tile
  encoders (by superblock row) and its loop restoration and temporal
  model scratch for later blocks, rows and frames, and shares its
  transform type lists, rather than allocating them again (about 5%
  less CPU, the same output).
- The AV1 encoder ranks transform types with an AVX2 estimate of
  their quantization error, level bits and end of block (the same
  output).
- The AV1 encoder's Wiener statistics fold a window's rows into planes
  of 16-bit words and sum them a row at a time (about 1.5% less CPU, the
  same output).
- The AV1 encoder's transform tree search and intra luma candidates
  save and restore the luma reconstruction alone.
- The AV1 encoder keeps a 4x4 block's mode info in one record rather
  than one array per field, so saving and restoring a block between
  candidates copies a row in one go (about 1% less CPU, the same
  output).
- The AV1 encoder predicts a block's luma from the block's own motion
  rather than its stored mode info, so the inter candidates' estimates no
  longer store it for each: the same streams, 2.3% less CPU.
- The AV1 encoder's filter intra prediction sums its seven taps unrolled,
  the 2D coefficient base contexts read their five neighbours unrolled,
  and the motion search keeps each vector component's rate for the
  search: the same streams, 4.4% less CPU.
- The AV1 encoder's directional intra prediction finds each sample's
  edge position and weight from its column's or row's (computed once)
  and writes by rows: the same streams, 1.6% less CPU.
- The AV1 encoder's whole-sample motion search measures a block reaching
  past the reference's edges from a copy with the edges extended, with
  the AVX2 SAD (it clamped each sample's position): the same streams,
  1.5% less CPU.
- The AV1 encoder's inter prediction and sub-sample motion search filter
  a block in two calls, each pass's taps in pairs with VPMADDWD on 16-bit
  intermediate values (it was one call a row, a multiply a tap): the
  same streams. With the AVX2 quantization below, speed 2 takes 12% less
  CPU (4.09 CPU-seconds a 1080p picture, 4.16 pictures a second).
- The AV1 encoder's first quantization pass is an AVX2 kernel and the
  intra edge filter reads a padded copy of the edge instead of clamping
  each tap: the same streams, quantization 1.3x and directional intra
  prediction 1.2x faster.
- The AV1 encoder switches the interpolation filter by block, as SVT-AV1
  does: every inter candidate estimated with EIGHTTAP, the best three with
  the smooth and sharp filters too (speed -1 and below code the best
  with each). Against SVT-AV1 preset 4, by VMAF +8.6% at speed 2 (from
  +9.7%) and +6.5% at speed 0 (from +7.7%), by PSNR-YUV the same, at the
  same speed. The candidates are sorted without reflection and the
  coefficient contexts read from a padded buffer: the same streams, 1.01
  times faster.
- The AV1 encoder's speed 2 leaves inter-intra out: 0.3% smaller by
  PSNR-YUV, 0.7% by VMAF (at speed 0 it is worth nothing either way,
  masked compound 1%).
- The AV1 encoder codes a key frame with the mini-GOP after it, its q set
  by the temporal model by how much the mini-GOP takes from it (SVT-AV1
  codes Free Solo's at q 16, ours was 44): against SVT-AV1 preset 4,
  +6.3% by PSNR-YUV at speed 0 (from +7.7%), +9.6% at speed 2 (from
  +11.7%), Free Solo +12.5% (from +21%).
- The AV1 encoder's temporal model is libaom's: each 16x16 block of a
  mini-GOP coded in the model at its frame's q (a DCT, quantized, its rate
  and distortion measured), predicted from the model's reconstructions,
  and what a reference's coding loss costs the frames after it handed
  back to the reference. 0.9% smaller by PSNR-YUV and 2.5% by SSIM at
  speed 2 (Blade Runner 2049 3.8%), at the same speed: against SVT-AV1
  preset 4, +7.7% at speed 0 (from +8.5%), +11.7% at speed 2.
- The AV1 encoder keeps the cores busy: every frame now uses the earlier
  mini-GOPs' frames only to depth 2 (as the anchors did), so the next
  mini-GOPs code while one's deepest frames do, four at once: 1.18 times
  the pictures a second at speed 2 for the same size (1080p on 24 cores:
  3.9 at speed 2, 2.25 at speed 0). The frames and sources are let go of
  once coded: 0.8 GB less memory at peak.
- The AV1 encoder's inter-intra masks are made once and blended in AVX2,
  and the transform search's distortions summed in AVX2: the same streams,
  1.03 times faster at speed 2.
- The AV1 encoder's forward and inverse transforms (the DCTs of 8 to 64
  points, the ADSTs of 8 and 16) run eight at a time in AVX2, generated
  from the Go butterflies by `tools/av1txasm`: the same streams, 1.10
  times faster at speed 2 (4.8 CPU seconds a 1080p picture).
- The AV1 encoder is 1.06 to 1.28 times faster again (speeds 2 to 0) for
  0.2 to 0.6% in BD-rate: inter candidates are costed with their largest
  transforms, DCT_DCT, and only the best one's transforms searched. Speed
  0 now takes 9.9 CPU seconds a 1080p picture (from 12.6).
- The AV1 encoder is 1.24 to 1.37 times faster (speeds 0 to 2) for 0.3 to
  0.5% in BD-rate: the extended partitions tried only where the halves
  and quarters already coded say they could win, a block's motion search
  done once for a superblock's partitions, and from speed 1 the filters'
  and the temporal model's searches cut short. Speed 2 now takes 5.6 CPU
  seconds a 1080p picture (from 7.6), +12.1% PSNR-YUV BD-rate against
  SVT-AV1 preset 4.

### Fixed

- The AV1 encoder on an x86-64 CPU without AVX2 predicted inter blocks
  and compound averages from rows mostly left unset (the Go fallback
  skipped the first multiple of 8 of each row): its streams did not
  decode to its reconstruction.

## [0.15.1] - 2026-10-26

### Changed

- `--scale` and `--tonemap` (and the tone mapping `--to-3d` does for an
  HDR source) run on an NVIDIA GPU when there is one, to the same pictures
  as on the CPU: a 4K Dolby Vision film made 3D at 1080p converts at 96
  pictures a second, from 33 (Dune: Part Two, RTX 5090), its video the
  same packet for packet.

## [0.15.0] - 2026-10-26

### Added

- `--to-3d` makes a 2D film 3D, out in any 3D layout (full or half side by
  side or over-under, MVC): each picture's depth estimated by Video Depth
  Anything Small (Apache-2.0), run in Go from its published checkpoint
  (downloaded once), the eyes made from it, the nearer covering the
  farther and what an eye sees behind an edge filled from the background
  side. `--3d-depth` and `--3d-screen` scale the depth and move it
  nearer or farther (by default 1.5 times the depth that scores best against the 3D discs', which spread theirs about twice as wide), `--depth-model` another
  checkpoint. Letterbox bars stay at the screen, cuts start the depth
  afresh, an HDR source is tone mapped. The depth runs on an NVIDIA GPU
  when there is one (`internal/cuda`: the CUDA driver API without cgo or
  the toolkit, kernels compiled to PTX ahead of time): a 1080p film
  converts at about 120 pictures a second on an RTX 5090 (110 with the
  refinement below; the GPU's depth of a picture beside the CPU's work on
  the one before, the network on the tensor cores with attention in one
  pass, the networks' inputs and the eyes made on the GPU); on the CPU,
  about one.
- `--to-3d` with `--subs-3d` or `--burn-subs`: the subtitles just in front
  of the made 3D picture beneath them (an offset sequence made from its
  depth), not at the screen behind what comes out of it.
- `--3d-screen-size` (with `--to-3d`): the screen's diagonal in inches;
  what is behind the screen is kept short of the eyes' separation there,
  eased in from 70% of it, so a projector's large screen never asks the
  eyes to turn outwards.
- `--3d-shots FILE` (with `--to-3d`): stretches of the film graded by
  hand, a line each, `START [END]` and `depth=`, `screen=` or `flat`.
- `--3d-preview` (with `--to-3d`): no conversion, but stills of it at
  eight places through the film, each at depths 1, 1.5, 2, 2.5 and the
  one asked, full side by side and red-cyan anaglyph JPEGs into
  `--output` as a directory, in seconds.
- `--to-3d` makes the credits flat, on the screen, as the 3D discs do:
  a picture that is mostly black with text-like strokes on it (measured
  on ten discs' end credits: the made right eye 18.5 dB and VMAF 23
  against the discs' before, 36.3 dB and 71 now; no film picture of the
  benchmark taken for credits).
- `--to-3d` puts a floating window where something in front of the screen
  meets the picture's left or right edge (`--3d-window`).
- `--to-3d`'s depth is corrected by a small network learnt from real 3D
  pairs (53 films; on held-out discs the made right eye 0.5 to 1 dB
  nearer theirs), its weights built in. `--3d-refine none` leaves it out,
  `--3d-refine FILE` uses weights of one's own: `tools/depthtrain` learns
  them from 3D films (`tools/stereobench -samples`), in Go on the CPU.
- `--to-3d`'s depth network has its last stages learnt anew from 39
  films' real 3D pairs (fans' automatic conversions screened out) (`--3d-tune`, on by default for the small
  network; in place of the refinement, which then stays off): on held-out
  discs the made right eye 0.1 to 0.9 dB nearer theirs and VMAF up to 7
  higher than the refined depth's, the glass shots most. `--3d-tune none`
  leaves the network as it is, `--3d-tune FILE` takes weights of one's
  own (`tools/depthtrain -tail`, on the GPU).

- `--3d-depth` and `--3d-screen` change a 3D film's depth (a disc, MV-HEVC
  or a side-by-side or over-under file), everything else kept: each
  pair's disparity measured between its eyes, each eye made again at
  the depth asked for from its own camera, what it then sees behind an
  edge taken from the other camera (so less depth than the film's
  invents little; more fills from the farther side, as `--to-3d` does),
  the whole moved nearer or farther by `--3d-screen`, the subtitles'
  offsets scaled and moved with it. The disparity is matched on an NVIDIA
  GPU when there is one (the CPU's matching, disparity for disparity, 40
  times faster): a 1080p film at about 31 pictures a second; on the CPU,
  about 3.

- `--output film.iso`: a Blu-ray 3D disc image of a 3D film (a 3D disc
  re-encoded, or `--to-3d`): its MVC video in a disc's two clips (the base
  view's with the audio and subtitles, the dependent view's), interleaved
  as an SSIF, with the clip infos, a playlist with the chapters and a
  title that plays it, in a UDF 2.50 file system. Players read it as a
  pressed disc (Kodi and CoreELEC as an ISO; a disc player burned to a
  BD-R). The subtitles' depth goes with them, as a disc's offset metadata
  in the dependent view (the made 3D picture's, or a 3D disc's own); the
  left eye's GOPs are a second at most, as a disc's must be.
- `--to-3d` fills what one eye sees and the other did not (behind an
  edge) with the background's edge carried across, not its texture
  mirrored: measured on the 3D discs' own depth, 1.8 dB nearer their
  right eyes in those places and VMAF 0.6 higher (no ghost of the edge).

- `--depth-model base` and `large`: Video Depth Anything's bigger
  networks (downloaded once; licensed CC-BY-NC-4.0, for non-commercial use
  only), each with its own mapping of depth to disparity. Measured, they
  are not better than the small one on whole films: see docs/2d-to-3d.md.

### Fixed

- An error after a picture was decoded (the encoder's, say) was taken for
  the GPU decoder's, which the decoder here then replaced, decoding the
  last stretch again; with a Dolby Vision enhancement layer being
  composed, that crashed. The error now stops the conversion as it is.
- `--to-3d` resumed an interrupted conversion with another
  `--depth-model`'s pictures: the network is part of what must match now.
- `--2d --remux` of a 3D Matroska file (both views in its one video track)
  copied the dependent view's NAL units too: the copy holds the base view
  alone now.

## [0.14.2] - 2026-10-19

### Fixed

- 3D subtitles: a window definition that claims more windows than it
  carries is read for the windows it has (Titanic 3D's disc failed its
  mux on one, 11 minutes in), and a display set the 3D rewrite cannot read
  is left out with a warning instead of failing the conversion.

## [0.14.1] - 2026-10-19

### Changed

- purego (the GPU libraries' loader, no cgo) 0.11.2, was 0.11.1.

### Fixed

- The GPU decoder comparison test is skipped when VideoToolbox's media
  engine fails a frame (kIOReturnError), as macOS CI's virtual machine does
  now and then; conversions already hand such a stream to the decoders here.

## [0.14.0] - 2026-10-19

### Added

- The AV1 encoder codes a picture as one tile, the fewest the limits allow
  (was about one a 512x512 area, 2x2 at 1080p): 5.9% smaller on the
  120-picture clips for 1.31 times the time, +5.7% against SVT-AV1 preset 4
  (which codes 1080p as one tile too).
- The AV1 encoder's inter frames take their CDFs from the reference nearest
  their depth in the pyramid (was LAST_FRAME's), as libaom takes its own
  layer's: 0.5% smaller on the 120-picture clips at the same speed, +11.6%
  against SVT-AV1 preset 4.
- What a library re-encode needs, in bdtools itself: `--audio-best` keeps
  the best track of each `--audio-lang` language; `--no-commentary` leaves
  commentaries out; `--default-audio` and `--default-subs` set the default
  tracks (a film in its own language, English subtitles on);
  `--subs-lang none`; an untagged Matroska track whose name says its
  language has it; and `--list --json` gives the tracks (names, forced and
  commentary flags, picture size) and the running time to a script.
- The AV1 encoder's directional intra prediction splits its rows where
  the edge it reads changes, not testing each sample (the same output):
  1.3% less CPU.
- The AV1 encoder's transform type ranking divides only the coefficients
  not quantized to 0 (the same output): 1.4% less CPU.
- The AV1 encoder's self guided restoration A and B in AVX2 (the same
  output): 1.5% less CPU.
- The AV1 encoder's self guided restoration statistics as dot products of
  each strength's rows, in AVX2 (the same output): 2% less CPU.
- The AV1 encoder's sub-sample motion search filters the eight
  neighbours of a step through their three columns' horizontal passes
  (the same output): 3.6% less CPU.
- The AV1 encoder's deblocking wide filters slide their sums from one
  sample to the next (the same output): 4% less CPU.
- The AV1 encoder's self guided restoration filter in AVX2 (the same
  output): 3% less CPU.
- The AV1 encoder's inter frames filter with EIGHTTAP throughout (the
  filter was switchable by block): 0.3% smaller on the 120-picture clips
  and 1.23 times faster, +12.2% against SVT-AV1 preset 4.
- The AV1 encoder's inter frames code quarter sample vectors only (eighth
  sample below q 128 before): 0.2% smaller on the 120-picture clips and 3%
  faster, +12.7% against SVT-AV1 preset 4.
- The AV1 encoder's end of block search prices the zeros it drops by
  their base level's symbol (was 0.25 bits each): 0.3% smaller on the
  120-picture clips for 2% more time, +13.1% against SVT-AV1 preset 4.
- The AV1 encoder's lambda is retuned for the end of block search (1, was
  0.6): 1.4% smaller on the 120-picture clips and 1.14 times faster,
  +13.4% against SVT-AV1 preset 4; key frames 4.5% smaller than SVT-AV1
  preset 4's on the six disc frames.
- The AV1 encoder's quantization searches each transform's end of block:
  the levels after a nonzero one zeroed where their distortion is worth
  less than their bits and the end's: 2.1% smaller on the 120-picture
  clips at the same speed, +14.4% against SVT-AV1 preset 4.
- The AV1 encoder refines a NEW_NEWMV block's two vectors together,
  each searched again for the prediction that, averaged with the
  other's, matches the source (to `slow`): 0.7% smaller on the
  120-picture clips for 9% more time, +16.4% against SVT-AV1 preset 4.
- The AV1 encoder's motion search also starts from two rings of points
  around the block, 8 and 24 samples out: 0.5% smaller on the
  120-picture clips at the same speed, +17.2% against SVT-AV1 preset 4.
- The AV1 encoder's temporal filter takes key frames too, with the six
  pictures after them, the filtered picture shown: 0.7% smaller on the
  120-picture clips (a key frame each), +17.8% against SVT-AV1 preset 4.
- The AV1 encoder's temporal filter is on: each mini-GOP's anchor coded
  from a motion compensated average of its neighbours, shown by an
  overlay frame, at strength 2 (libaom's 5 filters the disc sources too
  hard): 2.1% smaller on the 120-picture clips and 4% faster, +18.6%
  against SVT-AV1 preset 4.
- The AV1 encoder's mini-GOPs 32 pictures (were 16), a level more of
  the pyramid: 0.8% smaller on the 120-picture clips and 1.2 times
  faster, +20.2% against SVT-AV1 preset 4 (which codes 32 too).
- The AV1 encoder gathers the Wiener filter's statistics with AVX2: the
  same stream, 1.5% less CPU.
- The AV1 encoder's transform type ranking makes each column pass once
  for the types that share it: the same stream, 2.2% less CPU.
- The AV1 encoder's inter transform trees stop searching a split once
  it costs more than the whole: the same stream, 1% faster.
- The AV1 encoder ranks a transform's types by an estimate from their
  forward transforms and searches the best three by rate and distortion:
  0.6% smaller on the 120-picture clips and 1.09 times faster, +22.5%
  against SVT-AV1 preset 4.
- The AV1 encoder averages compound predictions (plain and distance
  weighted) with AVX2: 1.7% less CPU, the same stream.
- The AV1 encoder's forward and inverse transforms call their 1D
  transforms directly, their buffers no longer allocated on the heap:
  2.5% less CPU, the same stream.
- The AV1 encoder's compound blocks can take two frames on the same
  side of the frame (the unidirectional pairs, and the bidirectional
  syntax's with both frames earlier), in the frames with no later
  reference (the mini-GOPs' anchors), to `slow`: 0.1% smaller on the
  120-picture clips for 3% more time.
- The AV1 encoder codes in full only the inter candidates whose
  estimate is within 15% of the best one's (5% from `medium`): 1.08
  times faster on the 120-picture clips, 0.1% smaller.
- The AV1 encoder's inter prediction clips and widens with AVX2 and
  copies the reference's edges by rows: 5% less CPU, the same stream.
- The AV1 encoder skips a block's intra search in inter pictures when
  intra's estimate is well above inter's (from `medium`, nearer): 1.08
  times faster for 0.1% on the 120-picture clips.
- The AV1 encoder codes inter-intra blocks: a single reference block's
  prediction blended with a DC, V, H or smooth intra one, by a fading
  or a wedge mask, decoded bit-exact by libdav1d: 0.4% smaller on the
  120-picture clips at the same speed, +23.1% against SVT-AV1 preset 4.
- `--preset` sets the built-in AV1 encoder's speed: every tool searched
  to `slow`; at `medium` the transform trees decided with DCT_DCT,
  no warped motion or masked compound (1.51 times faster, 2.5% larger);
  from `fast` also no OBMC, four references and two candidates coded in
  full (1.86 times faster, 3.7% larger); at `slower` the partitions after a skipped whole block searched too, and every
  inter candidate coded in full (2.8 times slower, 2.3% smaller), from
  `veryslow` none pruned (5.3 times slower, 3.0% smaller, +2.8%
  against SVT-AV1 preset 4).
- The AV1 encoder's mini-GOPs 16 pictures (were 8): 1.1% smaller and a
  fifth faster on the 120-picture clips, +23.7% against SVT-AV1 preset 4.
- The AV1 encoder's temporal model sets each mini-GOP's anchor q (and
  its depth 2 frames') by how much the others take from it: 0.6%
  smaller (Frozen II 1.1%), +25.9% against SVT-AV1 preset 4.
- The AV1 encoder's temporal model on: it scales each superblock's
  lambda by how much later pictures take from it (nothing more to code,
  the rows still coded at once): 0.4% smaller (Frozen II 0.9%), +26.7%
  against SVT-AV1 preset 4.
- The AV1 encoder's bottom pictures 8 coarser than the run's q, a
  smaller lambda (0.6): 0.5% smaller, +27.2% against SVT-AV1 preset 4.
- The AV1 encoder's anchors and the frames just below them code finer
  (q index offsets 52, 52, 36, 20 by depth, were 40, 40, 28, 16): 0.9%
  smaller on the 120-picture clips (Frozen II 1.8%), +27.7% against
  SVT-AV1 preset 4. The temporal filter can take pictures after the
  anchor (a lookahead); it stays off (the disc sources have little noise
  for it to take out).
- Masked compound in the AV1 encoder (comp_group_idx: a wedge, one of
  sixteen with a sign, or the predictions' difference), the two best
  compound candidates estimated masked: 0.1% smaller, +29.1% against
  SVT-AV1 preset 4.
- The AV1 encoder's sub-sample filters in AVX2: 18% less CPU, 12% less
  time, the same stream. (A legacy SSE move left in AVX2 code made the
  first try slower than Go on the P-cores; the OCR kernel had one too.)
- The AV1 encoder 1.19 times faster again: an inter transform whose
  DCT_DCT quantizes to all zero tries no other type (+0.2% BD-rate),
  and the quantizer divides only for the nonzero levels (the same
  stream).
- The AV1 encoder codes the next mini-GOP's anchor while the frames
  below this one's are coded, and the frames of a depth at once (a frame
  refers only to frames above it in the pyramid; an anchor also to the
  last mini-GOP's frames to depth 2): 1.37 times faster on the two
  120-picture clips, for 0.2% BD-rate (+29.5% against SVT-AV1 preset 4).
- Local warped motion in the AV1 encoder (motion_mode LOCALWARP: an
  affine model fitted to the neighbours' motion): 0.2% smaller on the
  120-picture clips, +29.1% against SVT-AV1 preset 4.
- Temporal motion vectors in the AV1 encoder (use_ref_frame_mvs: the
  references' motion projected to give candidates): 1.7% smaller on the
  120-picture clips, +29.5% against SVT-AV1 preset 4. Distance weighted
  compound is there too, off (it gained nothing).
- The AV1 encoder searches all seven references (LAST2, LAST3 and
  ALTREF2 too) and six compound pairs: 0.9% smaller on the 120-picture
  clips, +31.7% against SVT-AV1 preset 4, for a tenth more time.
- More inter tools in the AV1 encoder: the compound modes with one NEW
  vector, switchable interpolation filters chosen per block by rate and
  distortion, and OBMC (overlapped block motion compensation): 1.3%
  smaller on the two 120-picture clips, +32.7% against SVT-AV1 preset 4
  (was +34%), for about a quarter more time.
- Loop restoration in the AV1 encoder (Wiener, self-guided or switchable,
  chosen per unit after CDEF, the unit size by rate and distortion), a
  smaller lambda and finer key frames: 3.5% smaller on two 120-picture
  1080p disc clips, +34% against SVT-AV1 preset 4 there (the 30-picture
  clips flattered the encoder, their key frame a quarter of the bits).
- The AV1 encoder faster and smaller: a tile's superblock rows coded at
  once (a wavefront: each row decides from the CDFs of the row above, the
  stream still exact and the same however scheduled), the HEVC encoder's
  AVX2 SAD and SATD, four inter candidates coded in full; about twice as
  fast, and +26.4% against SVT-AV1 preset 4 on the two clips (was +28%).
  A q index a superblock (delta_q) is supported; a temporal dependency
  model to set it is there but off (it cost 1.5% here).
- An AV1 encoder in Go (internal/av1): `--encoder builtin --codec av1`,
  the fallback when there is no GPU encoder and no SVT-AV1. Every stream
  the tests code is decoded by libdav1d to the encoder's own
  reconstruction, sample for sample.
  - Key frames: every intra tool (the directional modes with their
    angles, smooth and Paeth, filter intra, chroma from luma, the edge
    filter), all partitions (to 4x4, the extended ones), transform
    depths and types, rate-distortion quantisation, the deblocking
    filter and CDEF chosen by search; +0.3% BD-rate (PSNR-Y) against
    SVT-AV1 preset 4 `tune=1` on six 1080p disc frames.
  - Inter frames: mini-GOP pyramids of 8 (the anchor coded first and
    shown later), references before and after, compound prediction,
    skip mode, the motion vector stack and every single-reference mode,
    a motion search to 1/8 sample, inter transform trees, the CDFs
    carried from frame to frame, a q index by depth; on two 30-picture
    1080p clips +28% against SVT-AV1 preset 4.
  - Parallel: tiles, and a mini-GOP's frames that do not depend on each
    other, at once (the stream the same as one at a time). Still slow:
    1-3 s a 1080p picture.
  - libaom's temporal filter for the anchors is there but off: with only
    the pictures before an anchor in its window it cost 7% here.

- The Go H.264 encoder much closer to x264. Measured by BD-rate (PSNR-Y)
  against x264 medium `--tune psnr` on 240-picture clips from Blu-ray
  discs (live action and animation):
  - trellis quantisation: every residual block's levels (luma 4x4 and
    8x8, inter and intra, chroma AC) chosen for the least error plus
    lambda times their CABAC bits;
  - a B-pyramid: with two B pictures or more, the middle one is a
    reference for the others (a list modification keeps P pictures'
    nearest reference first);
  - intra prediction tried in P and B pictures wherever I_16x16 alone
    would come near the motion's cost (a cheap estimate gates it);
  - the 8x8 transform tried on every candidate near the best, not only
    on the winner;
  - B pictures decided with a larger lambda;
  - a lookahead of 40 frames at half resolution: a macroblock tree (each
    macroblock's quantiser lowered by how much later pictures predict
    from it), scene cut detection (a new scene starts with an IDR
    picture, x264's test), and its vectors as starting points for the
    motion search, which also goes coarse to fine.
  On Gravity, two Frozen II scenes and Blade Runner 2049 the mean goes
  from +41% to +8%; with Godzilla vs. Kong (fast action) added, the
  five's is +9%. It takes 4 times x264 medium's CPU.

- Interlaced H.264 in the Go decoder: field pictures (PAFF) and MBAFF
  frames, alone or mixed, CAVLC and CABAC, every slice type, with the
  MBAFF deblocking filter. 79 of the 80 interlaced JVT conformance
  streams decode as ffmpeg decodes them, frame for frame (13 are in the
  tests; CAMACI3_Sony_C, constrained intra prediction in MBAFF, is the
  one left), and x264's MBAFF output does too. Interlaced H.264 sources
  (1080i discs) are decoded here and deinterlaced (yadif) when no GPU
  decoder takes them, instead of going to ffmpeg.

- Dolby Vision profile 7 out with the Go HEVC encoder: `--dv-fel keep`
  and `--dv-fel reencode` take `--encoder builtin`, both layers coded
  here with the same picture structure, so a two-layer conversion needs
  no NVENC and no x265. On a 20-second 4K clip of a FEL disc it took
  0.7 times x265's time (`--dv-fel keep`, `--crf 16`).

- `--crop TOP:BOTTOM:LEFT:RIGHT` and `--scale 1080p` (or 2160p, 1440p,
  720p, 576p, 480p, WIDTHxHEIGHT) for 2D conversions: the picture cropped,
  then fitted in the box keeping its shape (never enlarged) by a Lanczos-3
  filter here, chroma kept at 4:2:0's siting. Every encoder takes the
  result. The PGS subtitle tracks are cut with the picture (a line in a
  black bar moved up into it), and a Dolby Vision film's RPUs say the
  active area they now have (level 5). A 4K FEL film cropped and scaled to
  1080p converts at 21 fps with the encoder here.
- `--crop auto`: the black bars found before the conversion. The
  conversion's own decoder decodes three pictures from a keyframe at each
  of twelve places in the video (discs, Matroska and MP4 read in places,
  without reading what lies between), and what is black in all that show
  anything is cropped (a fade does not count; a film whose shape changes
  keeps its largest picture). A few seconds for a disc: 138 rows above and
  below on Godzilla vs. Kong's 2.39:1, 15 columns at the sides of Hugo.
- `--tonemap`: an HDR picture (HDR10, HLG, Dolby Vision composed, HDR10+)
  made SDR, BT.709 with BT.1886's gamma. BT.2390's EETF on each pixel's
  max(R,G,B) in the PQ domain (hue and saturation kept), SDR white at
  HDR's reference white (203 cd/m²), bending from each shot's peak where
  the source gives one (Dolby Vision level 1, HDR10+'s MaxSCL), else
  MaxCLL or the mastering peak; out-of-gamut colours desaturated toward
  their luminance, hue kept; chroma resited to 4:2:0. No HDR metadata,
  RPU or enhancement layer is carried. A 4K Dolby Vision film cropped,
  scaled to 1080p and tone mapped converts at 16.6 fps with the encoder
  here.

- Text subtitles: a Matroska or MP4 source's SRT, ASS, SSA, WebVTT and
  timed text (tx3g, WebVTT in MP4) tracks are carried, as they are into
  Matroska (MP4's as SRT) and as tx3g into MP4 and MOV, plain text there.
  `--subs-file` adds SRT, ASS, SSA and WebVTT files as tracks (the
  language and the forced flag from the file name, or given). Matroska
  blocks now carry their durations (BlockGroups with BlockDuration).

- `--subs-ocr`: PGS subtitles read as text by a network trained here
  (internal/ocr, docs/ocr.md; no OCR tool): an SRT track beside each PGS
  track in Matroska, the tx3g track of an MP4. Italics are marked. On
  seven discs' tracks against their films' SRTs, 1.2% of characters
  differ, much of it the SRTs' own.

- `--start`, `--end` and `--duration`: part of a title or file converted,
  the sound (within half an audio frame), subtitles and chapters cut with
  the picture. A disc title is windowed as its playlist windows its clips,
  the clips outside not read; reading stops past the end.

- `--for appletv|coreelec|kodi|plex|quest|visionpro`: a player's settings
  (codec, depth, Dolby Vision form, 3D layout, subtitles as text), each
  only where the command line gives none.

- `--video-size 8G`: the CRF found for a video size before the conversion,
  from two seconds encoded at ten places with the conversion's own
  encoder at a few CRFs (a GOP's IDR picture counted apart): within about
  a tenth of the size on a disc's film, usually under.

- Batches: `--input` a directory converts every source in it into
  `--output` a directory, under the same paths, noting what is done;
  `--watch` goes on converting what arrives.

- `--compare OUTPUT` (with `--input` the source): PSNR, SSIM and VMAF
  measured here, picture by picture (internal/vmaf: libvmaf's integer VIF,
  ADM and motion extractors and its v0.6.1 models ported to Go, and its
  float SSIM), the same numbers its `vmaf` tool gives, to the digit; both
  videos decoded by the conversion's own decoders. Means, harmonic means,
  1st percentiles and worst pictures, or every picture to a CSV.

### Fixed

- A GPU decoder failing mid-stream (a virtual machine's media engine, as
  macOS CI's VideoToolbox does now and then) hands H.264 and HEVC to the
  decoder here from the last IDR, the pictures already out not repeated;
  it was only replaced before its first picture, the conversion failing
  after.
- A resumed conversion now starts over when `--crop`, `--scale`,
  `--tonemap` or the trim changed, instead of joining segments made with
  other settings.

- A 2D Matroska source no longer warns that its pictures had no
  dependent view.

- The Go HEVC encoder's output could change from run to run at 4K: its
  motion search waited for the reference's rows around the block, but
  searched around the predicted vector, which can be further down, and
  so read rows still being filtered. It now waits for the rows it
  searches.
- Less memory and CPU in the Go HEVC encoder: the fractional reference
  planes (every reference's luma at sixteen phases) are gone. They held
  280 MB a reference at 4K (37 GB at once, which ran a 4K Dolby Vision
  conversion out of memory); without them 1080p codes 5-18% faster and
  4K within 3%, the output within noise.

- Monochrome (4:0:0) H.264 came out with black chroma planes; they are
  grey now, as other decoders give it.

- The Go H.264 encoder's output depended on how its concurrent pictures
  were scheduled (a coder's search starting points were the vectors of
  whatever picture it coded last); they now come from the reference
  pictures, and the same frames always code to the same stream.
- Less CPU in the Go H.264 encoder's intra 4x4 mode ranking (an
  unrolled 4x4 SATD), about 5% overall.
- Less CPU in the encoder's wavefront: a worker waiting for the row
  above sleeps on that row instead of yielding to the scheduler, which
  cost a fifth of the CPU in its lock.

- An AAC-LC encoder in Go (`internal/aac`): mono to 5.1, mid/side
  stereo, a psychoacoustic model (Bark spreading, the threshold of
  hearing), a rate loop with a bit reservoir. By a noise-to-mask measure
  independent of its model it is 2 to 3.5 dB ahead of FFmpeg's AAC
  encoder at 96 to 448 kb/s on a film soundtrack (its SNR is lower: the
  noise goes under the masking threshold). `--audio-transcode aac` codes
  an MP4 output's DTS and PCM tracks with it (96 kb/s a channel) instead
  of AC-3. Its tables come from FFmpeg (LGPL); see NOTICE.
- AAC tracks are carried as they are: from MP4 and Matroska sources into
  Matroska and MP4 outputs (they were left out).
- An AC-3 encoder in Go (`internal/ac3`): mono to 5.1, every A/52 rate,
  rematrixing, the bits a frame has left spent on its channels. On a film
  soundtrack it measures 0.2 to 0.45 dB above ffmpeg's AC-3 encoder at
  640, 448, 320 and 192 kb/s (behind at 128 kb/s stereo, where ffmpeg
  couples the channels), at 80 times real time for 5.1.
- PCM tracks go into an MP4 as AC-3 from that encoder, no ffmpeg needed:
  7.1 and 7.0 folded to 5.1 and 5.0, 96 and 192 kHz brought to 48.
- A DTS decoder in Go (`internal/dts`): the core of DTS and DTS-HD
  streams, fixed point, bit for bit what FFmpeg's reference-exact mode
  decodes (on Blu-ray DTS and DTS-HD MA, and on FFmpeg's own streams).
  DTS tracks go into an MP4 as AC-3 through it and the encoder here, at
  about 40 times real time: audio needs no ffmpeg at all. Two of its
  tables come from FFmpeg (LGPL); see NOTICE.

## [0.13.0] - 2026-10-16

### Added

- Over-under output: `--layout ou` (the eyes stacked at full size, the
  left on top) and `--layout half-ou` (squeezed to the source's height),
  flagged top-bottom in the file, 3D subtitles drawn in both eyes.
- 3D sources in one frame: a side-by-side or over-under file (full or
  half) converts as a 3D source, to any 3D output or to 2D (the left
  eye). A Matroska file's stereo mode says so; `--input-layout` says it
  for the rest, or (`2d`) takes the frame as one picture.
- MP4 and QuickTime sources (`.mp4`, `.mov`, `.m4v`), read in Go: H.264,
  HEVC and AV1 video, AC-3, E-AC-3 and PCM audio, edit lists kept. An
  MV-HEVC file (Apple spatial video) is a 3D source, both views decoded
  here; a side-by-side or over-under one (st3d) is too.
- `probe.MP4` identifies an MP4 or QuickTime file from a sample: its
  tracks, sizes, languages and duration, and whether it is 3D: MV-HEVC
  (`LayoutMVHEVC`, unless Apple's `vexu` names one eye) or a frame holding
  both eyes (`st3d`). The movie box is at the file's start or end, so the
  first and last pieces of a download suffice; a read the sample lacks is
  a `*MissingDataError`. `probe.Path` takes `.mp4`, `.mov` and `.m4v`;
  `KindMP4` is new.
- MP4 and QuickTime output for every layout but MVC: H.264 (avc1), HEVC
  and AV1 (av01), a frame holding both eyes flagged (st3d) and shaped as
  in Matroska. `--burn-subs` draws a subtitle track into any MP4 output,
  in each eye's part of a 3D frame.
- `--encoder builtin` codes H.264 (8-bit) for every layout, not only
  MVC, and is the default for H.264 when no GPU encoder works and x264
  is missing.

## [0.12.0] - 2026-10-16

### Added

- `--encoder builtin` codes HEVC (`--codec h265`) with the encoder in this
  program: every layout but Dolby Vision's kept layers, 8 or
  10 bits, no x265 or GPU needed. `--crf` N codes at QP N-5, which matched
  x265 medium's CRF N in size and PSNR on a film minute. It is the
  automatic choice for HEVC when no GPU encoder works and x265 is
  missing. Picture sizes that are not multiples of 8 are padded and
  cropped by the conformance window.
- `--layout mvhevc` without NVIDIA: `--encoder builtin` codes MV-HEVC
  with the encoder in this program, the right eye a second layer
  predicted from the left (on a film slice it took 44% of the bytes of
  the right eye coded alone, at the same PSNR). It is the default for
  the layout when NVENC does not work here.
- `--burn-subs ID` draws a subtitle track into both eyes of an MV-HEVC
  picture, at the depth the disc gives it: the .mp4's players show no
  Blu-ray subtitles.
- MV-HEVC output keeps DTS and PCM tracks: ffmpeg codes them as AC-3
  (5.1 at most, 640 kb/s), timed from the source, gaps and late starts
  included. They were left out.
- The HEVC decoder decodes MV-HEVC's second view (`SetLayers(2)`): NVENC's,
  x265's and the encoder's own streams decode bit for bit as ffmpeg
  decodes them.

### Changed

- The HEVC encoder codes with sign data hiding, SAO and rate-distortion
  optimised quantisation: 9% smaller than x265 medium at equal PSNR on
  the film minute (1% before), at 51 pictures a second against 63.

## [0.11.0] - 2026-10-17

### Added

- An HEVC encoder in Go (`internal/hevc`), the groundwork for coding H.265
  without x265 or a GPU: I, P and hierarchical B pictures (groups of
  seven by default), rate-distortion decisions over the CU quadtree,
  transform trees, intra modes, merge, AMVP and motion search, WPP
  substreams coded in parallel and pictures in a pipeline that waits on
  reference rows, AVX2 for its kernels, 8 and 10 bits. Every picture is
  decoded back in the background and checked against the encoder's own,
  in display order. On a 1080p film minute it codes 63 pictures a second
  on a 24-core machine, about 1% smaller than x265 medium at equal PSNR
  (x265 medium: 93). bdtools does not use it yet; `cmd/hevcenc` codes raw
  video with it for development.

### Changed

- The HEVC decoder's 8-, 16- and 32-point inverse transforms run in AVX2
  (bit for bit the Go ones).

## [0.10.0] - 2026-10-16

### Added

- `--layout mvhevc` writes MV-HEVC in an MP4 or QuickTime file for Apple
  devices (Vision Pro, iPhone) and the Meta Quest: the left eye as an
  HEVC base layer, the right as a layer predicted from it, coded by NVENC
  in process, with Apple's stereo signalling (`vexu`, `hfov`, `lhvC`) and
  `--spatial-fov`, `--spatial-baseline` and `--spatial-disparity` for
  what the file states. Audio goes in as AC-3 or E-AC-3 (a TrueHD track's
  AC-3 core); subtitles are left out. The file states the disc's colour
  signalling, or BT.709 for an HD disc whose stream states none. The
  output is 8-bit unless `--bit-depth 10` asks otherwise. Verified on
  Apple's profile, with ffmpeg 8, and on a Meta Quest with SKYBOX 2.0.2.

### Changed

- The NVENC binding speaks NVENC API 13 (driver 570 and later), which
  MV-HEVC needs.

## [0.9.0] - 2026-10-15

### Added

- `--layout mvc` writes a frame-packed 3D MKV (the dependent view in a
  `mvcC` BlockAddition) for players with an MVC decoder, and codes both
  eyes with the H.264 encoder here (`--encoder builtin`, the default
  for this layout): the right eye from the left and from its own past
  and future pictures, the left as High profile with B pictures. One
  slice per picture in both views, as players' MVC decoders stutter on
  more; a picture's macroblock rows are decided in parallel instead (a
  wavefront), and the B pictures of a group and the next reference are
  coded at once, in both views. The transforms, quantiser and block
  matching run in AVX2. A feature film codes at about 30 frames a
  second on a 24-core machine. `--encoder software` uses x264 for the
  left eye instead; a GPU encoder is refused, as players' MVC decoders
  fail on NVENC's output. What was learnt on the Amlogic decoder is in
  `docs/mvc-player-compatibility.md`.
- `--layout mvc --encoder copy` keeps a 3D source's left eye exactly as
  it is (no generation loss on the 2D picture, nothing to encode for it)
  and codes only the right eye, smaller.
- `--aq N` (`--layout mvc`, the built-in encoder): adaptive quantisation,
  each macroblock's quantiser moved by its energy. Off by default: on
  Gravity it costs about a VMAF point at equal size, whichever way the
  offsets are centred.
- `qcmp -every N` scores every Nth picture, for a film-length comparison
  in a fraction of the time; `qcmp` reads MVC MKV files and scores both
  eyes.
- `BDTOOLS_CPUPROFILE=file` writes a CPU profile of a run.

### Fixed

- `--remux` of a 3D disc with nothing else given was refused ("cannot
  change the bit depth"): the 10-bit default meant for encodes was applied
  to it. A remux keeps the disc's depth.
- `mvc.NewAUReader` on a pipe returned nothing until a megabyte had
  arrived, which deadlocked an encoder feeding it small pictures (the
  dark opening of a film) while waiting for its first access unit back.

## [0.8.6] - 2026-10-12

### Fixed

- `--dv-fel keep` on a Mac (VideoToolbox decoding) could rebuild a
  picture's enhancement layer against another picture's base layer, and
  come out no nearer the source than `reencode`: the base layer it decodes
  again went to the decoder with timestamps in decoding order, often all
  the same, and VideoToolbox gives pictures back in timestamp order. They
  now carry their place in display order, and a picture out of it stops
  the encode rather than spoil it. This was also the macOS CI's flaky
  `TestRunnerKeepsFELLayers`.
- Encoding a Matroska file whose video stream states one frame rate and
  whose timestamps run at another followed the stream, and the picture
  drifted from the sound: a UHD disc remux stating 24 in its HEVC stream
  but playing at 24000/1001 came out 7 s short over two hours. The file's
  own timing now wins, with a warning. A frame duration also now reads as
  the nearest standard rate, so 24 is no longer taken for 24000/1001.

### Added

- `tools/qcmp -cambi` scores banding too, with Netflix's CAMBI (through PQ
  for an HDR source), in the encode and in the source, and tells where the
  encode bands most, for a look by eye.

## [0.8.5] - 2026-10-10

### Fixed

- `--name-details` names an NVENC H.264 or HEVC encode by the constant
  quality it was made at, `CQ26` for `--crf 20`, not `QP20`: since 0.8.3
  NVENC encodes at a constant quality, not a constant QP, and the name
  claimed an encode that did not happen (and matched the older file's).

### Added

- `--name-details` names the high dynamic range the file carries, after
  the resolution: `DV`, `HDR10+`, `HDR10`, `HLG` (`2160p DV HDR10 HEVC
  10bit CQ24 NVENC`).

## [0.8.4] - 2026-10-10

### Fixed

- A conversion starting over because an earlier run left segments made
  with other settings (or an older bdtools) deleted the audio and subtitles
  this run had begun demuxing, and failed at the mux after encoding the
  whole film ("open ….thd: no such file or directory"). Only the old
  segments are removed now.

## [0.8.3] - 2026-10-10

### Changed

- The defaults suit the source: with no `--crf`, a 3D disc encodes at 20,
  Ultra HD (HDR10, HDR10+, Dolby Vision or SDR) at 18, HD at 16, each
  measured with VMAF against its source to keep its worst pictures about as
  near it. `--codec` defaults to `h265` (was `h264`), `--bit-depth` to 10
  whenever the codec and encoder can (was the source's), and `--subs-3d` to
  `both` (was `off`; `off` still with `--remux`). The run says which
  settings it chose and for what kind of source.
- NVENC encodes H.264 and HEVC at a constant quality (ffmpeg's
  `-rc vbr -cq`, at `--crf` plus 6, under 50 Mbit/s for HD and 100 above)
  rather than a constant QP. At the same size it is nearer the source on
  every clip measured: +0.1 to +1.0 VMAF on the mean, +0.2 to +2.3 on the
  worst 1% of pictures. A clean film comes out about the size it did at
  the same `--crf`; a grainy one 13–58% smaller, at a lower score on the
  grainiest. A conversion begun with the old one starts over rather than
  resuming.

### Added

- `tools/qcmp`, which measures encodes against their source: PSNR and VMAF
  (mean, 1st percentile, worst), for Matroska sources (a Dolby Vision FEL
  source's layers composed) and 3D Blu-ray streams.

## [0.8.2] - 2026-10-10

### Changed

- `--dv-fel keep` and `reencode` quantise the enhancement layer at `--crf`
  plus 12 by default, not `--crf` less 6. Measured on a 4K FEL feature,
  the finer layer made the file about 3.5 times as large as `compose`'s for a
  picture `compose` comes within a dB of at half that size; now the two
  layers come out the size of `compose` and as near the disc. The
  documentation has the measurements, and recommends `compose` for keeping
  a film near the disc at a fraction of its size. A conversion begun with
  the old default starts over rather than resuming at the new one.

### Fixed

- `--dv-fel keep` and `reencode` held every access unit of the film in
  memory (each kept RPU was a slice of its access unit, about 1 MB a frame
  at 4K), until the system ran out of memory partway through a feature.
  They now hold about 4.5 GB throughout, as `compose` does.
- `--dv-fel keep` and `reencode` on a source whose first pictures have no
  enhancement layer (a clip cut from a film) wrote profile 8.1 without the
  layer, while saying they kept it. They keep it, a neutral enhancement
  layer for those pictures.
- With x265 (`--encoder software`), the enhancement layer could be coded
  with a run of B-frames shorter than the base layer's where its pictures
  went from flat to detailed, and the mux refused the layers. x265 is now
  given every picture's type.
- `--audio-codec truehd` (and other spellings, such as `TRUE-HD`) did not
  find a Matroska source's TrueHD track.

### Added

- `BDTOOLS_PPROF=localhost:6060` serves Go's profiles while bdtools runs,
  for finding where its memory or time goes.
- `tools/felrd` measures Dolby Vision FEL encodes (any `--dv-fel`) against
  the picture the source's layers compose to: size per layer and PSNR.

## [0.8.1] - 2026-10-09

### Fixed

- Kodi playing a 3D conversion drew the flat subtitle tracks' wide lines
  (over 960 pixels, as two-line subtitles often are) larger, shifted right
  and cut off: it takes any subtitle wider than half its plane for a
  side-by-side one. They are written as two pieces side by side now, drawn
  as before by every player. `tools/pgskodi` fixes a `.sup` extracted from
  a film converted earlier.

### Changed

- The MKV's writing application says which bdtools made it (`bdtools
  v0.8.1`), not only that bdtools did.

## [0.8.0] - 2026-10-09

### Added

- Decoding through ffmpeg where no GPU decoder works: 2D HEVC (Ultra HD),
  VC-1 and MPEG-2 sources, with their HDR10, HDR10+ and Dolby Vision, now
  convert on every platform with ffmpeg 6.1 or later. Each picture keeps
  its own timestamp; the pictures are the ones NVDEC gives.
- An MPEG-2 decoder in Go, with a Go deinterlacer (yadif's algorithm): MPEG-2
  Blu-rays and DVDs convert with no GPU and no ffmpeg. Within the
  transform's tolerance of ffmpeg's decode on the ISO conformance streams.
- A VC-1 decoder in Go (Advanced Profile: progressive, interlaced frame and
  field pictures): VC-1 Blu-rays convert with no GPU and no ffmpeg, each
  picture byte-identical to ffmpeg's decode (the SMPTE conformance streams,
  and minutes of a real disc). About 110 fps for 1080p.
- An HEVC decoder in Go (Main and Main 10): 2D Ultra HD Blu-rays, with
  HDR10, HDR10+ and Dolby Vision (FEL composed, or kept as profile 7
  layers), convert with no GPU and no ffmpeg. Byte-identical to ffmpeg's
  decode on the 152 JCT-VC conformance streams of those profiles. Pictures
  decode several at a time (frame threading, each CTB row loop filtered as
  it is decoded), and within a picture its slices and wavefront rows in
  parallel, with AVX2 kernels for motion compensation: about 250 fps for a
  disc's 4K stream on 24 threads, the speed of ffmpeg's decoder. Streams of
  the format range extensions still go to ffmpeg.
- VAAPI decoding of HEVC on Linux (Intel and AMD GPUs), with the HEVC
  parser here driving it: byte-identical to ffmpeg on the 152 conformance
  streams on an Intel GPU, 95 fps for a disc's 4K stream with about one CPU
  core. A 4K Dolby Vision FEL conversion decoded, composed and encoded on
  an Intel iGPU runs at 47 fps.
- VAAPI decoding of MPEG-2, the MPEG-2 parser here driving it, its interlaced
  frames deinterlaced here as with the decoder in Go: frame and field
  pictures within the inverse transform's tolerance of the decoder in Go
  (71 to 80 dB on the conformance streams).
- Matroska remuxes of MPEG-2 discs (the `V_MPEG2` track).
- VAAPI decoding of 2D H.264 (progressive), the H.264 decoder here parsing:
  byte-identical to it on 65 of the 66 conformance streams it decodes, on
  an Intel GPU.
- Interlaced 2D H.264 (1080i discs: field pictures, MBAFF) decodes through
  ffmpeg where neither NVDEC nor VideoToolbox does; the decoder here takes
  progressive H.264 only, and before this such a source decoded to no
  frames.
- Matroska remuxes of VC-1 Blu-rays: the `V_MS/VFW/FOURCC` (WVC1) track, and
  PCM audio in `A_MS/ACM`.
- VideoToolbox decoding on macOS (H.264 and HEVC, 10-bit included),
  checked picture by picture against ffmpeg's decode on CI's Macs.
- NVDEC on Windows (its structures as Windows lays them out, generated
  from NVIDIA's headers; not yet tried on Windows hardware).
- `--dv-fel keep` and `reencode` (profile 7 out) with x265 (`--encoder
  software`), where there is no NVENC: x265 runs in process for both layers,
  set up to code them alike.

### Changed

- The READMEs describe the tools as they are now (2D, Ultra HD, HDR and
  Dolby Vision, the decoders and which takes what), and `bdtools`' starts
  with examples of common tasks; `bdtools --help` shows a few.

### Fixed

- NVDEC's frame rate is stated reduced (24000/1001, not 96000/4004).

## [0.7.0] - 2026-10-08

### Added

- 2D Blu-rays, Ultra HD included, and 2D Matroska files: converted as a 2D
  film (no stereo mode), with the same codec, quality, encoder and track
  choices, and resuming. `--2d` converts a 3D source's base view alone. A
  disc with no 3D title has its 2D feature converted.
- NVDEC decoding in process (no cgo; Linux for now): H.264 and HEVC
  (10-bit included) bit-identical to ffmpeg's decoders, MPEG-2 within its
  transform's tolerance, VC-1 untried; 580 fps for 4K 10-bit HEVC.
  `--decoder auto|gpu|cpu`; without a GPU decoder H.264 decodes here.
- `--remux` into a `.mkv` for 2D sources (a 3D disc's base view with
  `--2d`, or a Matroska file): the H.264 or HEVC video untouched, with the
  chosen tracks and chapters, from the random access point at or before
  IN. `--name-details` names it `Remux`.
- A stream that states no frame rate takes the container's (a playlist's,
  or a Matroska track's frame duration or frame spacing).
- HDR10 and HDR10+ are kept through a conversion: the colour signalling
  (BT.2020, PQ/HLG) stated by every encoder (NVENC, VAAPI, VideoToolbox,
  x265, SVT-AV1, ffmpeg) and in Matroska's Colour element; the mastering
  display and content light level on every keyframe; HDR10+'s dynamic
  metadata on every frame it was on. HEVC as SEI, AV1 as metadata OBUs.
- Dolby Vision profile 7 (an Ultra HD disc's, FEL or MEL) is kept by a
  `--remux` into Matroska: the enhancement layer (PID 0x1015) and RPU go
  into the HEVC track as players expect them, with the Dolby Vision
  configuration record. A Matroska source keeps its Dolby Vision in a
  remux, and a `.m2ts` remux keeps the enhancement layer's stream.
- Dolby Vision through a conversion to HEVC, as profile 8.1: each frame
  carries its picture's RPU, converted from profile 7 as dovi_tool's mode
  2 does (byte-identical on every RPU of the test clips), with the profile
  8.1 configuration record. The RPU reader and writer are in Go.
- A Dolby Vision full enhancement layer (FEL) is composed into the picture
  in a conversion: the base layer mapped by each RPU and corrected by the
  enhancement layer (decoded on a second NVDEC session, upsampled), in Go
  with AVX2 kernels, run beside decoding and encoding (a few percent
  slower than the base layer alone). `--dv-fel drop` keeps the base layer
  as it is.
- Or the full enhancement layer is kept as a layer: profile 7 out, the
  source's RPUs unchanged, the enhancement layer on a second NVENC session
  coded in step with the base layer. `--dv-fel keep` rebuilds it for the
  encoded base layer (decoded again as it is written), so the composition
  makes up for the base layer's encoding error; `--dv-fel reencode`
  re-encodes the source's. `--dv-el-crf` sets its quality.

### Changed

- `--bit-depth` defaults to the source's: 10 for a 10-bit source when the
  codec can, 8 otherwise (Blu-ray 3D included, so 3D output is unchanged).

### Known limits

- Decoding a 2D source other than H.264 (Ultra HD HEVC, VC-1, MPEG-2)
  needs NVDEC, so Linux with an NVIDIA GPU; so do the Dolby Vision and HDR
  conversions of such sources. Remuxes and 3D conversions work everywhere.
  See "What works where" in the README.

## [0.6.0] - 2026-10-08

### Changed

- The project is now **bdtools** (github.com/brunoga/bdtools), the first
  step towards 2D and Ultra HD Blu-ray. The command `mvctools` is now
  `bdtools`, and its image `ghcr.io/brunoga/bdtools`. The module path is
  `github.com/brunoga/bdtools`; the decoder moved to its own package,
  `github.com/brunoga/bdtools/mvc` (still package `mvc`), and `probe` and
  `m2ts` are `github.com/brunoga/bdtools/probe` and `.../m2ts`. An
  interrupted conversion's work directory is now `.<output>.bdtools`, so a
  run interrupted under the old name starts over.

## [0.5.3] - 2026-10-07

### Changed

- With `--subs-3d both` the first flat subtitle track is marked default.
  Left unmarked, Kodi could take a 3D track, which in frame-packed playback
  it draws squeezed into one eye and looks jagged. `mkvpropedit FILE --edit
  track:s1 --set flag-default=1 --edit track:s2 --set flag-default=0 ...`
  sets the flags on a file made before.

## [0.5.2] - 2026-10-07

### Fixed

- Full side-by-side output now states its display size the way mkvmerge
  does (3840x2160 for a 3840x1080 pair). Without it, players built on
  ffmpeg, Kodi and CoreELEC among them, took each eye for 3840 wide: the
  file showed as "3D UHD", at 64:9 in 2D, and CoreELEC chose a 4K output
  mode, which cannot be frame packed. `mkvpropedit FILE --edit track:v1
  --set display-width=3840 --set display-height=2160` fixes a file made
  before, in place.

## [0.5.1] - 2026-10-07

### Fixed

- A PGS segment longer than its PES packet holds (a full-screen subtitle
  graphic, such as the end credits Avatar's Blu-ray draws as subtitles)
  was written cut short, which made the mux fail with "not a .sup file" at
  the end of a film. It is now completed from the next packet.

## [0.5.0] - 2026-10-06

### Added

- `probe` reports video bit depth: on a disc, the depth Blu-ray allows the
  coding; in Matroska, the Colour element's or the codec configuration's.
- `probe` reports the MVC view's frame size, from the dependent clip's clip
  info, which lists the MVC stream in its 3D extension.
- `--bit-depth 10`: HEVC Main 10 or 10-bit AV1, in process on NVENC, VAAPI
  and VideoToolbox, through ffmpeg, and with x265 and SVT-AV1. Less banding,
  and about 4% smaller at equal quality on NVENC HEVC, at no cost in speed.
  `--name-details` adds `10bit`.
- `mvc.Y4MWriter.Depth` writes 10-bit Y4M (C420p10).
- An interrupted conversion resumes: the video is encoded in segments of
  2,500 frames into a work directory named after the output, and the same
  command run again encodes only what no finished segment holds, giving
  the same file an uninterrupted run would. Other settings or another
  source start over, as does `--restart`. Ctrl-C now stops a conversion
  cleanly.
- `--subs-3d on|both`: subtitles drawn into both halves of the side-by-side
  frame at the depth the disc gives them (the offset metadata in the MVC
  stream, the sequence the playlist assigns each track), for players that
  show the frame as it is; `both` keeps the flat track too. Squeezed with the
  picture for `--layout half`.

### Changed

- The work directory is `.<output name>.mvctools` beside the output (or
  under `--temp`) rather than a random `mvctools-*` one.

## [0.4.1] - 2026-10-06

### Fixed

- The module declared `go 1.27` without needing it, which forced every
  module importing `probe` onto Go 1.27. It now declares `go 1.26.2`.

## [0.4.0] - 2026-10-06

### Added

- `probe`: identifies a Blu-ray image or Matroska file from a pre-download
  sample — a torrent's first and last pieces, or a Matroska file's first
  32 KiB — reporting 2D or 3D and how (MVC, side by side, top-bottom), the
  feature's duration and its tracks, from what the container states. A
  sample missing what is needed is a `*MissingDataError` naming the bytes,
  never a panic or a guess. It does not reach the decoder.
- `bdmv.OpenImage` reads a disc image from an `io.ReaderAt` (a partial one
  included), and every disc has `Close`.

### Fixed

- mvctools left the disc image of a bare stream file's language lookup
  open, and a disc open when choosing its title failed.
- A Matroska prefix that ends inside an element after the tracks (a cover
  image attachment) reads as its header instead of failing.

## [0.3.1] - 2026-10-06

### Fixed

- A picture whose start code fell in the last bytes of one of the muxer's
  1 MiB reads was merged into the picture before it and lost, breaking the
  pictures that referenced it until the next keyframe (one picture in
  Raya's 4.3 GB stream; any H.264 or HEVC conversion could be hit). The
  muxer now keeps the rest of a read as it was read.

## [0.3.0] - 2026-10-06

### Added

- `--codec av1`: AV1 output from NVENC (RTX 40 and later) and VAAPI (Intel
  Arc / Core Ultra, recent AMD) in process or through ffmpeg, and from
  SVT-AV1 in software (`SvtAv1EncApp`, else ffmpeg's `libsvtav1`). The
  Matroska muxer writes AV1 (`V_AV1` with an `av1C`) from a bare OBU stream
  or IVF. `--crf` keeps its 0-51 scale, mapped onto AV1's quantiser index
  so a number gives about the quality it gives in HEVC (measured on NVENC:
  AV1 11-15% smaller at equal PSNR). VideoToolbox has no AV1 encoder.
- `--remux` joins a title made of several clips again, now in process: each
  clip is cut to its play item's window (from the GOP that opens at or
  before IN, while pictures decode before OUT) and moved onto one
  continuous timeline — PTS, DTS, PCR and arrival times — so the result is
  a single stream that plays and seeks like one clip.
- `--encoder mediafoundation` (`mf`): Intel and AMD GPUs on Windows encode in
  process through the Media Foundation encoder their driver installs, with
  no ffmpeg; `auto` tries it after NVENC. It is tested in CI with
  Microsoft's software encoder, not yet on a GPU.
- `--name-details` names the output after what it is: layout, resolution
  per eye, codec and quality setting, encoder and main audio track, e.g.
  "Moana (2016) 3D FSBS 1080p HEVC QP20 NVENC TrueHD-Atmos 7.1.mkv".
- `--playlist` picks the title of a disc image or folder by its playlist,
  instead of the one the playlists suggest.
- After the mux, a timeline line gives where the picture and each audio
  track start and end, with a warning when the picture's length is not the
  source's.
- With `--keep-fallback`, a Matroska source's lossy track that stands in for
  TrueHD's core (an "AC3 compatibility" track) is kept beside it, as the core
  is on a disc.

### Changed

- The Docker image is Debian instead of Alpine, with the VAAPI drivers for
  Intel and AMD, and asks the NVIDIA container toolkit for the video
  capability: on Alpine, NVIDIA's glibc libraries could not load, so no GPU
  encoder worked in the container.
- `--check`, and the check before a run, try a GPU encoder reached through
  ffmpeg with a short encode: an ffmpeg without it is reported as unusable.
- GPU encoders make a keyframe every 250 frames, as x264 and x265 do,
  instead of every 2 s: 7% smaller at the same quality.
- Tracks that hold nothing in the part played are reported in one line.

### Fixed

- The AC-3 core of a TrueHD track starts at its own timestamp, not the
  TrueHD frame's beside it (up to 16 ms off for its first second).
- NVENC on Windows on Arm passed its codec GUIDs by reference; that
  platform passes a 16-byte struct in registers.

## [0.2.0] - 2026-10-06

### Added

- Progress lines give the total number of frames up front (from the
  playlist's or file's length and the stream's frame rate), then how far
  along the conversion is and an estimate of the time left.
- `mvctools` reads Matroska remuxes of 3D discs (MakeMKV, mkvmerge) in
  process, like a disc: the video track's MVC access units go straight to
  the decoder, and the audio and subtitle tracks keep their names and forced
  flags in the output.
- Both commands print a banner with their name and version in their help,
  and `mvcdec` has `-version`.

### Fixed

- Audio and picture stay in step when a disc starts one after the other.
  Every track was placed at zero, so a soundtrack the disc starts late
  played early for the whole film (0.3 s on Moana, 0.14 s on The Lion King)
  and so did a picture that starts late (almost a second on Raya and both
  Toy Story discs). Tracks now start, and continue across any gap, where
  the source's timestamps put them. The tsMuxeR and mkvmerge pipeline had
  the same fault.

### Removed

- tsMuxeR and mkvmerge are no longer used: the built-in demuxer and muxer do
  everything they did. `--demuxer` and `--muxer` are gone, and so are both
  tools from the Docker image.
- MP4, MOV and VOB sources are no longer accepted (they went to tsMuxeR):
  MVC travels on Blu-rays and in Matroska remuxes of them.
- A title made of several clips can no longer be remuxed (that, too, was
  tsMuxeR's); it still converts.

## [0.1.0] - 2026-10-05

### Added

- `mvc`: a pure-Go H.264/MVC (stereo high profile) decoder producing both
  views of every access unit, with AVX2 assembly kernels on amd64 and Go
  fallbacks everywhere else; bit-exact against the JVT conformance corpus
  and edge264 on real Blu-ray 3D content.
- `mvcdec`: decodes an MVC stream (m2ts, Annex B, or a demuxed pair) to raw
  YUV or Y4M, side by side or top-and-bottom.
- `mvctools`: converts a Blu-ray 3D source to a side-by-side MKV, or remuxes
  it; moved here from pipeliner (where it was `mvc2sbs`) and now decodes with
  the built-in decoder instead of an external edge264, so `--swap-lr` no
  longer needs ffmpeg and the frame rate is taken from the stream.
- `mvctools` reads Blu-ray sources with its own demuxer by default: a disc
  image or folder is read once and in place — no extraction, no demuxed copy
  of either view — and a `--remux` copies packets directly, with no tools.
  The audio and subtitle files it writes are byte-identical to tsMuxeR's.
  `--demuxer tsmuxer` keeps the old pipeline; Matroska, MP4 and VOB sources
  use it automatically.
- Title selection reads the playlists and counts each stretch of a clip once,
  so a looped menu or decoy playlist that runs longer than the feature is no
  longer chosen; between copies of the feature, the one with chapters wins.
- Chapters from the playlist are carried into the MKV.
- `mvctools` writes the MKV with its own Matroska muxer by default, so a
  conversion needs no tool but the encoder. Its output matches mkvmerge's
  packet for packet (checked on a whole film); `--muxer mkvmerge` keeps
  mkvmerge.
- `mvctools` drives NVENC, VAAPI and VideoToolbox in process through their
  system libraries, loaded at run time (no cgo, no ffmpeg): the frames go
  from the decoder straight into the encoder's buffers, half-SBS squeezed on
  the way. `auto` tries them before ffmpeg; `--gpu-api ffmpeg` keeps ffmpeg.
  With NVENC a minute of film converts in 7.0 s instead of 7.9 s (full SBS)
  and 5.0 s instead of 7.5 s (half SBS).

### Fixed

- `--crf` with VideoToolbox no longer runs backwards: it was passed as
  ffmpeg's `-q:v`, where higher is better, so the default 18 asked for low
  quality. It now maps onto VideoToolbox's scale with lower better.
- Audio and subtitles before the playlist's IN time (or a loose stream's
  first picture) and after its OUT time are no longer muxed. tsMuxeR's demux
  keeps them, which put the sound ahead of the picture on discs whose audio
  starts early (1.16 s on The Wild Robot).

[Unreleased]: https://github.com/brunoga/bdtools/compare/v0.25.1...HEAD
[0.25.1]: https://github.com/brunoga/bdtools/compare/v0.25.0...v0.25.1
[0.25.0]: https://github.com/brunoga/bdtools/compare/v0.24.0...v0.25.0
[0.24.0]: https://github.com/brunoga/bdtools/compare/v0.23.0...v0.24.0
[0.23.0]: https://github.com/brunoga/bdtools/compare/v0.22.0...v0.23.0
[0.22.0]: https://github.com/brunoga/bdtools/compare/v0.21.0...v0.22.0
[0.21.0]: https://github.com/brunoga/bdtools/compare/v0.20.0...v0.21.0
[0.20.0]: https://github.com/brunoga/bdtools/compare/v0.19.0...v0.20.0
[0.19.0]: https://github.com/brunoga/bdtools/compare/v0.18.1...v0.19.0
[0.18.1]: https://github.com/brunoga/bdtools/compare/v0.18.0...v0.18.1
[0.18.0]: https://github.com/brunoga/bdtools/compare/v0.17.0...v0.18.0
[0.17.0]: https://github.com/brunoga/bdtools/compare/v0.16.0...v0.17.0
[0.16.0]: https://github.com/brunoga/bdtools/compare/v0.15.1...v0.16.0
[0.15.1]: https://github.com/brunoga/bdtools/compare/v0.15.0...v0.15.1
[0.15.0]: https://github.com/brunoga/bdtools/compare/v0.14.2...v0.15.0
[0.14.2]: https://github.com/brunoga/bdtools/compare/v0.14.1...v0.14.2
[0.14.1]: https://github.com/brunoga/bdtools/compare/v0.14.0...v0.14.1
[0.14.0]: https://github.com/brunoga/bdtools/compare/v0.13.0...v0.14.0
[0.13.0]: https://github.com/brunoga/bdtools/compare/v0.12.0...v0.13.0
[0.12.0]: https://github.com/brunoga/bdtools/compare/v0.11.0...v0.12.0
[0.11.0]: https://github.com/brunoga/bdtools/compare/v0.10.0...v0.11.0
[0.10.0]: https://github.com/brunoga/bdtools/compare/v0.9.0...v0.10.0
[0.9.0]: https://github.com/brunoga/bdtools/compare/v0.8.6...v0.9.0
[0.8.6]: https://github.com/brunoga/bdtools/compare/v0.8.5...v0.8.6
[0.8.5]: https://github.com/brunoga/bdtools/compare/v0.8.4...v0.8.5
[0.8.4]: https://github.com/brunoga/bdtools/compare/v0.8.3...v0.8.4
[0.8.3]: https://github.com/brunoga/bdtools/compare/v0.8.2...v0.8.3
[0.8.2]: https://github.com/brunoga/bdtools/compare/v0.8.1...v0.8.2
[0.8.1]: https://github.com/brunoga/bdtools/compare/v0.8.0...v0.8.1
[0.8.0]: https://github.com/brunoga/bdtools/compare/v0.7.0...v0.8.0
[0.7.0]: https://github.com/brunoga/bdtools/compare/v0.6.0...v0.7.0
[0.6.0]: https://github.com/brunoga/bdtools/compare/v0.5.3...v0.6.0
[0.5.3]: https://github.com/brunoga/bdtools/compare/v0.5.2...v0.5.3
[0.5.2]: https://github.com/brunoga/bdtools/compare/v0.5.1...v0.5.2
[0.5.1]: https://github.com/brunoga/bdtools/compare/v0.5.0...v0.5.1
[0.5.0]: https://github.com/brunoga/bdtools/compare/v0.4.1...v0.5.0
[0.4.1]: https://github.com/brunoga/bdtools/compare/v0.4.0...v0.4.1
[0.4.0]: https://github.com/brunoga/bdtools/compare/v0.3.1...v0.4.0
[0.3.1]: https://github.com/brunoga/bdtools/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/brunoga/bdtools/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/brunoga/bdtools/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/brunoga/bdtools/releases/tag/v0.1.0
