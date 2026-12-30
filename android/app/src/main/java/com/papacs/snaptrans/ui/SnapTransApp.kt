package com.papacs.snaptrans.ui

import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.compose.ui.res.painterResource
import com.papacs.snaptrans.BuildConfig
import com.papacs.snaptrans.R
import com.papacs.snaptrans.config.AppSettings

private val green = Color(0xFF096B5C)
private val ink = Color(0xFF152F40)
private val muted = Color(0xFF486371)

@Composable
internal fun SnapTransApp(
    settings: AppSettings, running: Boolean, granted: Boolean, available: Boolean,
    downloading: Boolean, message: String?, update: (AppSettings) -> Unit,
    checkUpdate: () -> Unit, updateLabel: String, updateStatus: String?,
    download: () -> Unit, start: () -> Unit, stop: () -> Unit, save: () -> Unit,
) {
    MaterialTheme(colorScheme = lightColorScheme(primary = green, onPrimary = Color.White,
        surface = Color.White, onSurface = ink, outline = Color(0xFF80979B))) {
        val ready = available || (settings.cloud && settings.isConfigured)
        Column(Modifier.fillMaxSize().background(Color(0xFFF2F6F7)).safeDrawingPadding()
            .verticalScroll(rememberScrollState()).padding(horizontal = 20.dp, vertical = 18.dp),
            verticalArrangement = Arrangement.spacedBy(14.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Box(Modifier.size(44.dp).background(Color(0xFF075B53), RoundedCornerShape(15.dp)), Alignment.Center) {
                    Image(painterResource(R.drawable.ic_app), null, Modifier.size(32.dp))
                }
                Spacer(Modifier.width(12.dp))
                Text("snapTrans",fontWeight=FontWeight.Bold,color=ink,fontSize=25.sp,modifier=Modifier.weight(1f))
                Text(if (running) "● 服务运行中" else "英语 → 简中", color=green,fontSize=13.sp)
            }
            Surface(shape = RoundedCornerShape(24.dp),color=ink) {
                Column(Modifier.padding(20.dp),verticalArrangement=Arrangement.spacedBy(10.dp)) {
                    Text(if (running) "回到要阅读的应用" else "一只手翻译当前屏幕",
                        fontSize=21.sp,lineHeight=29.sp,fontWeight=FontWeight.Bold,color=Color.White)
                    Text("轻点悬浮按钮翻整屏，直接拖动换位置。\n长按后上下滑动选段，松手翻译。\n按住「原文」对照，轻点 × 退出。\n长按 × 上下拖动工具栏。",fontSize=14.sp,lineHeight=22.sp,color=Color(0xFFD3E6EE))
                    Button(onClick=if (running) stop else if (ready) start else download,
                        enabled=running || ready || !downloading,
                        modifier=Modifier.fillMaxWidth().heightIn(min=52.dp),
                        colors=ButtonDefaults.buttonColors(containerColor=Color(0xFF9BE6D0),contentColor=ink,disabledContentColor=Color.White)) {
                        Text(when { running -> "停止服务并释放授权"; ready -> "开启屏幕翻译"
                            downloading -> "正在准备语言包…"; else -> "下载英中离线包" },fontWeight=FontWeight.Bold)
                    }
                    if (!ready) Text("首次下载约 35 MB，建议使用 Wi-Fi。也可以在下方配置云端翻译。",color=Color(0xFFBED3DE),fontSize=12.sp,lineHeight=18.sp)
                }
            }
            if (!message.isNullOrBlank()) Text(message,color=green,fontSize=14.sp)
            Panel {
                Row(verticalAlignment=Alignment.CenterVertically) {
                    Text("本地快译",fontWeight=FontWeight.Bold,modifier=Modifier.weight(1f))
                    if(available) Text("离线可用",color=green,fontSize=13.sp)
                    else TextButton(download,enabled=!downloading) { Text(if(downloading) "下载中…" else "准备语言包") }
                }
                Text("在手机上识别英文和翻译。截图只在内存中处理。",color=muted,fontSize=13.sp,lineHeight=19.sp)
                HorizontalDivider(color=Color(0xFFE2EAEC))
                Row(verticalAlignment=Alignment.CenterVertically) {
                    Text("左手操作",modifier=Modifier.weight(1f))
                    Switch(settings.leftHand,{update(settings.copy(leftHand=it))})
                }
                Text(if(granted) "悬浮按钮已授权。结束会话后，再次启动需重新授权截屏。" else "首次开启屏幕翻译需要悬浮窗和截屏授权。分享图片到 snapTrans 无需这两项权限。",color=muted,fontSize=13.sp,lineHeight=19.sp)
            }
            Panel {
                Row(verticalAlignment=Alignment.CenterVertically) {
                    Text("云端精译",fontWeight=FontWeight.Bold,modifier=Modifier.weight(1f))
                    Switch(settings.cloud,{update(settings.copy(cloud=it))})
                }
                Text("开启并保存后，将所选范围内的英文发送给配置的服务。精译在原位更新，不上传截图。",color=muted,fontSize=13.sp,lineHeight=19.sp)
                if(settings.cloud) {
                    OutlinedTextField(settings.apiKey,{update(settings.copy(apiKey=it))},Modifier.fillMaxWidth(),
                        label={Text("API Key")},visualTransformation=PasswordVisualTransformation(),singleLine=true)
                    OutlinedTextField(settings.baseUrl,{update(settings.copy(baseUrl=it))},Modifier.fillMaxWidth(),
                        label={Text("兼容接口地址")},singleLine=true)
                    OutlinedTextField(settings.model,{update(settings.copy(model=it))},Modifier.fillMaxWidth(),
                        label={Text("模型")},singleLine=true)
                    Button(save,modifier=Modifier.fillMaxWidth()){ Text("保存精译设置") }
                }
            }
            Row(verticalAlignment = Alignment.CenterVertically) {
                Column(Modifier.weight(1f)) {
                    Text("snapTrans  ${BuildConfig.VERSION_NAME}", fontSize = 14.sp, color = ink)
                    Text(updateStatus ?: "本地翻译由 Google ML Kit 提供",
                        fontSize = 12.sp, lineHeight = 17.sp, color = if (updateStatus == null) muted else green)
                }
                TextButton(onClick = checkUpdate) { Text(updateLabel) }
            }
        }
    }
}

@Composable
private fun Panel(content: @Composable ColumnScope.()->Unit) {
    Surface(color=Color.White,shape=RoundedCornerShape(20.dp)) {
        Column(Modifier.fillMaxWidth().padding(18.dp),verticalArrangement=Arrangement.spacedBy(10.dp),content=content)
    }
}
