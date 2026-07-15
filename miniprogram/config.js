// 小程序对接配置
// 生产环境：已部署到云服务器，走 HTTPS 域名（真机可直接使用）
// 本地调试：可改回 http://127.0.0.1/api（微信开发者工具模拟器 + 本机 Docker）
module.exports = {
  apiBase: 'https://xingmengai.top/api',
  // devMode=true 时显示「开发模式登录」按钮，微信登录被拦截；正式使用请保持 false
  devMode: false,
}
