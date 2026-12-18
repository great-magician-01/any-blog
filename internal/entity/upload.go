package entity

// UploadKind 是附件在前端的展示分类，决定上传后以图片、播放器还是链接插入。
type UploadKind string

const (
	KindImage UploadKind = "image"
	KindAudio UploadKind = "audio"
	KindVideo UploadKind = "video"
	KindFile  UploadKind = "file"
)

// Upload 是一次成功上传后的结果元数据。
type Upload struct {
	URL  string
	Mime string
	Kind UploadKind
	Name string
	Size int64
}
