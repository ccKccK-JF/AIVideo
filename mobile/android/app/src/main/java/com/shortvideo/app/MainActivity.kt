package com.shortvideo.app

import android.net.Uri
import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.compose.foundation.layout.padding
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Explore
import androidx.compose.material.icons.filled.Person
import androidx.compose.material.icons.filled.VideoLibrary
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.navigation.NavDestination.Companion.hierarchy
import androidx.navigation.NavGraph.Companion.findStartDestination
import androidx.navigation.NavType
import androidx.navigation.navArgument
import androidx.navigation.compose.*
import com.shortvideo.app.network.NetworkClient
import com.shortvideo.app.ui.screens.*
import com.shortvideo.app.ui.theme.*

class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        NetworkClient.init(this)
        setContent {
            ShortVideoTheme {
                AppNavigation()
            }
        }
    }
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun AppNavigation() {
    val navController = rememberNavController()
    val items = listOf(
        Screen.Plaza,
        Screen.Discovery,
        Screen.Me
    )

    Scaffold(
        bottomBar = {
            val navBackStackEntry by navController.currentBackStackEntryAsState()
            val currentDestination = navBackStackEntry?.destination
            val showBottomBar = currentDestination?.route in items.map { it.route }

            if (showBottomBar) {
                NavigationBar {
                    items.forEach { screen ->
                        NavigationBarItem(
                            icon = { Icon(screen.icon, contentDescription = null) },
                            label = { Text(screen.label) },
                            selected = currentDestination?.hierarchy?.any { it.route == screen.route } == true,
                            onClick = {
                                navController.navigate(screen.route) {
                                    popUpTo(navController.graph.findStartDestination().id) {
                                        saveState = true
                                    }
                                    launchSingleTop = true
                                    restoreState = true
                                }
                            }
                        )
                    }
                }
            }
        }
    ) { innerPadding ->
        NavHost(
            navController = navController,
            startDestination = Screen.Plaza.route,
            modifier = Modifier.padding(innerPadding)
        ) {
            composable(Screen.Plaza.route) {
                VideoListScreen(
                    onVideoClick = { videoId, episodeId, videoUrl, title ->
                        val encodedUrl = Uri.encode(videoUrl)
                        val encodedTitle = Uri.encode(title)
                        navController.navigate("player/$videoId/$episodeId?videoUrl=$encodedUrl&title=$encodedTitle")
                    },
                    onUploadClick = {
                        navController.navigate("upload")
                    }
                )
            }
            composable(Screen.Discovery.route) {
                GeneratedFeedScreen(episodeId = 1L) // Default to first episode for now
            }
            composable(Screen.Me.route) {
                val context = androidx.compose.ui.platform.LocalContext.current
                var isLoggedIn by remember { mutableStateOf(com.shortvideo.app.data.UserManager.isLoggedIn(context)) }

                if (isLoggedIn) {
                    ProfileScreen(
                        onLogout = {
                            isLoggedIn = false
                            navController.navigate(Screen.Plaza.route) {
                                popUpTo(navController.graph.findStartDestination().id) {
                                    inclusive = true
                                }
                            }
                        }
                    )
                } else {
                    LoginScreen(
                        onLoginSuccess = { isLoggedIn = true },
                        onBack = { navController.navigate(Screen.Plaza.route) }
                    )
                }
            }
            composable("upload") {
                VideoUploadScreen(
                    onBack = { navController.popBackStack() },
                    onUploadSuccess = { navController.popBackStack() }
                )
            }
            composable(
                "player/{videoId}/{episodeId}?videoUrl={videoUrl}&title={title}",
                arguments = listOf(
                    navArgument("videoId") { type = NavType.LongType },
                    navArgument("episodeId") { type = NavType.LongType },
                    navArgument("videoUrl") { type = NavType.StringType },
                    navArgument("title") { type = NavType.StringType }
                )
            ) { backStackEntry ->
                val videoId = backStackEntry.arguments?.getLong("videoId") ?: 0L
                val episodeId = backStackEntry.arguments?.getLong("episodeId") ?: 0L
                val videoUrl = backStackEntry.arguments?.getString("videoUrl") ?: ""
                val title = backStackEntry.arguments?.getString("title") ?: ""
                PlayerScreen(
                    videoId = videoId,
                    episodeId = episodeId,
                    initialVideoUrl = videoUrl,
                    initialTitle = title,
                    onBack = { navController.popBackStack() }
                )
            }
        }
    }
}

sealed class Screen(val route: String, val label: String, val icon: androidx.compose.ui.graphics.vector.ImageVector) {
    object Plaza : Screen("plaza", "广场", Icons.Default.VideoLibrary)
    object Discovery : Screen("discovery", "发现", Icons.Default.Explore)
    object Me : Screen("me", "我的", Icons.Default.Person)
}
