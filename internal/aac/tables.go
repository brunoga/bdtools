package aac

// tables_gen.go holds the Huffman code books and the scale factor bands
// of ISO/IEC 14496-3. gentables makes it from VisualOn's AAC encoder. To
// make it again, set VOAACENC to a checkout of vo-aacenc and run go
// generate in this folder.

//go:generate go run ./gentables -o tables_gen.go $VOAACENC/aacenc/src/aac_rom.c
