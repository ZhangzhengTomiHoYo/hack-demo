# video/

放视频文件的目录。

## 命名约定

默认期望文件名 `drama1.mp4`（与 `../data/feed.json` 中的 `video_filename` 对应）。

如果你的视频是别的名字，**有两个选项**：

1. **重命名你的视频**为 `drama1.mp4` 放在这里（最简单）
2. **改 `../data/feed.json`** 里所有 `video_filename` 字段为你的实际文件名

## 访问

服务启动后，浏览器访问：

```
http://localhost:8080/api/video/drama1.mp4
```

应能直接播放视频（支持 Range，可拖动）。
