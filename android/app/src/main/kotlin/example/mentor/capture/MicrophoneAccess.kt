package example.mentor.capture

import android.app.Activity
import android.content.Context
import android.content.pm.PackageManager
import androidx.core.app.ActivityCompat
import androidx.core.content.ContextCompat

/**
 * The microphone permission, asked for at the moment of first need — session start
 * (TK-C2), not app launch.
 *
 * ## The ordering story 1.3 marked as temporary is CLOSED (story 1.8)
 *
 * At story 1.3 this prompt was the first thing a member met when they tapped to begin, and
 * that was recorded here as not the contract's final ordering. It is no longer the
 * ordering. The vendor-permission sheet now comes first: this object is
 * reached only from `SessionController.beginSession`, which in turn is reached only after
 * a grant has been recorded with the server or is already noted on this device
 * (EXPERIENCE.md's "Mic permission (OS)" state pattern: "OS prompt at the moment of first
 * need", after the vendor permission).
 *
 * The vendor permission's actual trigger is voice or transcript data reaching a third-party AI provider —
 * which the turn path engages, not the microphone prompt — and the server enforces that
 * independently of anything this client believes (seamcheck held the
 * gate's placement in the turn handler — then assertion 18, retired at story 1.3 with the
 * composition root).
 */
object MicrophoneAccess {

    enum class Decision { GRANTED, DENIED, PERMANENTLY_DENIED }

    fun current(context: Context): Decision =
        if (ContextCompat.checkSelfPermission(context, android.Manifest.permission.RECORD_AUDIO)
            == PackageManager.PERMISSION_GRANTED
        ) {
            Decision.GRANTED
        } else {
            Decision.DENIED
        }

    /**
     * Whether a refusal is the permanent kind.
     *
     * Android distinguishes "not yet asked" from "asked and refused" from "refused and do
     * not ask again", and only the last needs a member to go to system settings.
     * `shouldShowRequestPermissionRationale` returning false **after** a refusal is the
     * permanent case. Getting this wrong sends a member to Settings for a switch they
     * could have flipped from a prompt — or leaves them tapping a prompt that will never
     * appear again.
     */
    fun classify(activity: Activity, granted: Boolean): Decision = when {
        granted -> Decision.GRANTED
        ActivityCompat.shouldShowRequestPermissionRationale(
            activity,
            android.Manifest.permission.RECORD_AUDIO,
        ) -> Decision.DENIED
        else -> Decision.PERMANENTLY_DENIED
    }
}
