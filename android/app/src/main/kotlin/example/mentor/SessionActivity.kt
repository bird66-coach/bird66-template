package example.mentor

import android.content.Intent
import android.net.Uri
import android.os.Bundle
import android.provider.Settings
import androidx.activity.ComponentActivity
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.platform.LocalContext
import androidx.lifecycle.compose.LocalLifecycleOwner
import androidx.lifecycle.lifecycleScope
import example.mentor.capture.CaptureLog
import example.mentor.capture.LogcatCaptureSink
import example.mentor.content.ContentKey
import example.mentor.content.ContentStore
import example.mentor.session.SessionController
import example.mentor.session.SessionScreen

/**
 * The session surface, and the only Activity.
 *
 * "Session is home; there is no other home" (EXPERIENCE.md), which is why there is one
 * Activity and no navigation graph: a second home would be a second place the app could
 * open to, and the idle screen is the one it always opens to.
 */
class SessionActivity : ComponentActivity() {

    override fun onCreate(savedInstanceState: Bundle?) {
        // The instrument, installed before anything can need it. Every failure in this
        // path arrives as silence, and the iOS client spent three device sessions
        // diagnosing one without a log (trap 4). `adb logcat -s MentorCapture`.
        CaptureLog.install(LogcatCaptureSink())

        // Edge to edge, because the eyebrow sits below the display cutout and the nav
        // above the gesture inset (UX-DR32).
        enableEdgeToEdge()
        super.onCreate(savedInstanceState)

        setContent {
            val context = LocalContext.current
            val content = remember { ContentStore.from(context) }
            val controller = remember {
                SessionController(
                    context = applicationContext,
                    scope = lifecycleScope,
                    serviceNotificationText = content[ContentKey.SESSION_SERVICE_NOTIFICATION],
                )
            }
            val state by controller.state.collectAsState()

            val permission = rememberLauncherForActivityResult(
                ActivityResultContracts.RequestPermission()
            ) { granted -> controller.onPermissionResult(this, granted) }

            LaunchedEffect(controller) {
                controller.requestMicrophone = {
                    permission.launch(android.Manifest.permission.RECORD_AUDIO)
                }
            }

            // The platform's remove-animations setting, read once and passed down, so no
            // composable reaches for a system service of its own and a test can drive both
            // paths (NFR-14, UX-DR31).
            val reduceMotion = remember {
                Settings.Global.getFloat(
                    context.contentResolver,
                    Settings.Global.ANIMATOR_DURATION_SCALE,
                    1f,
                ) == 0f
            }

            SessionScreen(
                state = state,
                reduceMotion = reduceMotion,
                content = { content[it] },
                onToggleSession = { controller.toggleSession(this) },
                onDismissPointer = controller::dismissPointer,
                onCallPointerNumber = { number ->
                    // SIGNPOST, NEVER DISPATCH. ACTION_DIAL opens the dialler
                    // with the number entered and waits for the member to press call.
                    // ACTION_CALL would place it, which is dispatch and is forbidden — and
                    // it is one word away, which is why the distinction is written here
                    // rather than assumed.
                    startActivity(Intent(Intent.ACTION_DIAL, Uri.parse("tel:$number")))
                },
                onSelectDestination = controller::select,
                // Story 1.8. The grant reaches the server first, then the
                // local note, then the OS prompt, then the session.
                onGrantPermission = { controller.grantPermission(this) },
                onDeclinePermission = controller::declinePermission,
                onOpenAiAndYourData = controller::openAiAndYourData,
                onCloseAiAndYourData = controller::closeAiAndYourData,
                // Story 1.9: the transcript, one tap away, and its setting.
                onOpenSettings = controller::openSettings,
                onCloseSettings = controller::closeSettings,
                onSetTranscriptKeepOpen = controller::setTranscriptKeepOpen,
            )
        }
    }
}
