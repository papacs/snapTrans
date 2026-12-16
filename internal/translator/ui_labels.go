package translator

import "strings"

// Whole UI labels only. No substring replacement in prose, product names,
// file paths or amounts. Keep both directions together for unambiguous pairs.
var uiLabelPairs = []struct{ english, chinese string }{
	{"Save changes", "保存更改"},
	{"Discard changes", "放弃更改"},
	{"Save as", "另存为"},
	{"Save all", "全部保存"},
	{"Select all", "全选"},
	{"Deselect all", "取消全选"},
	{"Copy link", "复制链接"},
	{"Copy image", "复制图片"},
	{"Copy to clipboard", "复制到剪贴板"},
	{"Paste as plain text", "粘贴为纯文本"},
	{"Open file", "打开文件"},
	{"Open folder", "打开文件夹"},
	{"New folder", "新建文件夹"},
	{"New window", "新建窗口"},
	{"New tab", "新建标签页"},
	{"Close tab", "关闭标签页"},
	{"Open in new tab", "在新标签页中打开"},
	{"Check for updates", "检查更新"},
	{"Update now", "立即更新"},
	{"Restart now", "立即重启"},
	{"Restore defaults", "恢复默认设置"},
	{"Learn more", "了解更多"},
	{"Show details", "显示详细信息"},
	{"Hide details", "隐藏详细信息"},
	{"Privacy policy", "隐私政策"},
	{"Terms of service", "服务条款"},
	{"Change password", "修改密码"},
	{"Reset password", "重置密码"},
	{"Remember me", "记住我"},
	{"Go back", "返回上一页"},
}

func init() {
	for _, pair := range uiLabelPairs {
		key := strings.ToLower(pair.english)
		fastTranslationsToChinese[key] = pair.chinese
		fastTranslationsToEnglish[pair.chinese] = pair.english
		fastTranslationsToEnglish[key] = pair.english
	}
}
