package selphy

func NewImgReaderForTest(fsize int64, w, h int) *imgreader {
	return &imgreader{
		fsize: fsize,
		w:     w,
		h:     h,
	}
}

func FileHeaderForTest(r *imgreader, offset, length uint32) []byte {
	return r.file_header(offset, length)
}
