package com.shortvideo.app.ui.screens

import androidx.compose.foundation.layout.*
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import android.widget.Toast
import com.shortvideo.app.network.NetworkClient
import kotlinx.coroutines.launch

@Composable
fun LoginScreen(
    onLoginSuccess: () -> Unit,
    onBack: () -> Unit
) {
    var isRegisterMode by remember { mutableStateOf(false) }
    var username by remember { mutableStateOf("") }
    var password by remember { mutableStateOf("") }
    var nickname by remember { mutableStateOf("") }
    val scope = rememberCoroutineScope()
    val context = LocalContext.current

    Column(
        modifier = Modifier
            .fillMaxSize()
            .padding(24.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.Center
    ) {
        Text(if (isRegisterMode) "创建新账号" else "欢迎回来", fontSize = 28.sp, fontWeight = FontWeight.Bold)
        Text(
            if (isRegisterMode) "加入我们，体验精彩短剧互动" else "登录以体验更多互动功能",
            color = MaterialTheme.colorScheme.secondary,
            modifier = Modifier.padding(bottom = 32.dp)
        )

        OutlinedTextField(
            value = username,
            onValueChange = { username = it },
            label = { Text("用户名") },
            modifier = Modifier.fillMaxWidth()
        )
        Spacer(modifier = Modifier.height(16.dp))

        if (isRegisterMode) {
            OutlinedTextField(
                value = nickname,
                onValueChange = { nickname = it },
                label = { Text("昵称") },
                modifier = Modifier.fillMaxWidth()
            )
            Spacer(modifier = Modifier.height(16.dp))
        }

        OutlinedTextField(
            value = password,
            onValueChange = { password = it },
            label = { Text("密码") },
            visualTransformation = PasswordVisualTransformation(),
            modifier = Modifier.fillMaxWidth()
        )
        Spacer(modifier = Modifier.height(32.dp))

        Button(
            onClick = {
                if (username.isBlank() || password.isBlank() || (isRegisterMode && nickname.isBlank())) {
                    Toast.makeText(context, "请填写完整信息", Toast.LENGTH_SHORT).show()
                    return@Button
                }

                scope.launch {
                    try {
                        if (isRegisterMode) {
                            val response = NetworkClient.apiService.register(mapOf(
                                "username" to username,
                                "password" to password,
                                "nickname" to nickname
                            ))
                            if (response.code == 200 && response.data != null) {
                                val userWithToken = response.data.user.copy(token = response.data.token)
                                com.shortvideo.app.data.UserManager.saveUser(context, userWithToken)
                                Toast.makeText(context, "注册成功", Toast.LENGTH_SHORT).show()
                                onLoginSuccess()
                            } else {
                                Toast.makeText(context, "注册失败: ${response.msg}", Toast.LENGTH_SHORT).show()
                            }
                        } else {
                            val response = NetworkClient.apiService.login(mapOf(
                                "username" to username,
                                "password" to password
                            ))
                            if (response.code == 200 && response.data != null) {
                                val userWithToken = response.data.user.copy(token = response.data.token)
                                com.shortvideo.app.data.UserManager.saveUser(context, userWithToken)
                                Toast.makeText(context, "登录成功", Toast.LENGTH_SHORT).show()
                                onLoginSuccess()
                            } else {
                                Toast.makeText(context, "登录失败: ${response.msg}", Toast.LENGTH_SHORT).show()
                            }
                        }
                    } catch (e: Exception) {
                        Toast.makeText(context, "网络错误", Toast.LENGTH_SHORT).show()
                    }
                }
            },
            modifier = Modifier.fillMaxWidth().height(50.dp)
        ) {
            Text(if (isRegisterMode) "注册" else "登录")
        }

        Spacer(modifier = Modifier.height(16.dp))

        TextButton(onClick = { isRegisterMode = !isRegisterMode }) {
            Text(if (isRegisterMode) "已有账号？去登录" else "没有账号？去注册")
        }

        TextButton(onClick = onBack) {
            Text("返回广场", color = MaterialTheme.colorScheme.secondary)
        }
    }
}
