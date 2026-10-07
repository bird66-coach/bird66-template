package example.mentor.capture

import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.Service
import android.content.Context
import android.content.Intent
import android.content.pm.ServiceInfo
import android.os.Build
import android.os.IBinder
import androidx.core.app.NotificationCompat

/**
 * Keeps the microphone alive while a session is live and the screen is locked or the app
 * is backgrounded.
 *
 * On Android this is not optional plumbing: **the platform blocks microphone access for a
 * backgrounded app** unless a foreground service with `foregroundServiceType="microphone"`
 * is running. Targeting API 34+ additionally requires the `FOREGROUND_SERVICE_MICROPHONE`
 * permission, and the while-in-use rule means the service cannot be created from the
 * background — so it is started at session start, while the app is foregrounded.
 *
 * ## It stops at session end, and that is a rule rather than hygiene
 *
 * **Nothing is left listening.** It is the same requirement
 * from the safety side — when the dial closes capture, the member leaves by closing the
 * app and nothing is listening after that. A foreground service that outlived its session
 * would be a microphone held open by a product that had been told to stop.
 *
 * ## The notification is member-facing product speech
 *
 * Its text is a DRAFT content key like every other string (UX-DR34). It is a
 * **system-mandated service notification, not a push notification** — the push-notification rule is not in play,
 * so the notification-copy change control does not attach to it (TK-B5).
 */
class SessionCaptureService : Service() {

    override fun onBind(intent: Intent?): IBinder? = null

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        val text = intent?.getStringExtra(EXTRA_NOTIFICATION_TEXT).orEmpty()
        startForeground(NOTIFICATION_ID, buildNotification(text), micType())
        CaptureLog.event("service: foreground microphone service started")
        // NOT_STICKY: if the system kills this, it must not resurrect a microphone service
        // for a session the member is no longer in.
        return START_NOT_STICKY
    }

    override fun onDestroy() {
        CaptureLog.event("service: stopped — nothing is left listening")
        super.onDestroy()
    }

    private fun micType(): Int =
        if (Build.VERSION.SDK_INT >= 29) ServiceInfo.FOREGROUND_SERVICE_TYPE_MICROPHONE else 0

    private fun buildNotification(text: String): Notification {
        val manager = getSystemService(NotificationManager::class.java)
        if (manager.getNotificationChannel(CHANNEL_ID) == null) {
            manager.createNotificationChannel(
                NotificationChannel(
                    CHANNEL_ID,
                    // The channel name is what a member sees in system notification
                    // settings. It is member-facing, so it comes from content like
                    // everything else.
                    text.ifEmpty { CHANNEL_ID },
                    // LOW: no sound, no vibration, no heads-up. This is a status line the
                    // platform requires, not the product asking for attention — and
                    // nothing about a coaching session should buzz.
                    NotificationManager.IMPORTANCE_LOW,
                ).apply { setShowBadge(false) }
                // No badge: a badge is a count, and counts are banned outright
                // (UX-DR4).
            )
        }
        return NotificationCompat.Builder(this, CHANNEL_ID)
            .setContentText(text)
            .setSmallIcon(android.R.drawable.presence_audio_online)
            .setOngoing(true)
            .setSilent(true)
            .setShowWhen(false)
            // No timer, no chronometer, no progress. `setUsesChronometer` would put a
            // running count of session length in front of the member, which the rules
            // forbid — and it is exactly the affordance a notification invites.
            .setPriority(NotificationCompat.PRIORITY_LOW)
            .build()
    }

    companion object {
        private const val CHANNEL_ID = "session-capture"
        private const val NOTIFICATION_ID = 1
        private const val EXTRA_NOTIFICATION_TEXT = "notification_text"

        fun start(context: Context, notificationText: String) {
            context.startForegroundService(
                Intent(context, SessionCaptureService::class.java)
                    .putExtra(EXTRA_NOTIFICATION_TEXT, notificationText)
            )
        }

        fun stop(context: Context) {
            context.stopService(Intent(context, SessionCaptureService::class.java))
        }
    }
}
