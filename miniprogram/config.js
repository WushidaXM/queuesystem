// 小程序对接配置
// Docker 部署后 API 经 Nginx 暴露在 80 端口
//
// 微信开发者工具「模拟器」：可用 127.0.0.1 / localhost（与本机 Docker 通信）
// 手机「真机预览/真机调试」：不能用 127.0.0.1，须改成本机局域网 IP（ipconfig 查看）
module.exports = {
  apiBase: 'http://127.0.0.1/api',
  devMode: true,
}
