package anxinguo.internal.heic

import android.graphics.Bitmap
import android.graphics.BitmapFactory
import android.graphics.ImageDecoder
import java.io.ByteArrayOutputStream
import java.nio.ByteBuffer
import kotlin.math.max
import kotlin.math.min

// Android's own decoder handles HEIF where the system has one (Android 9
// and later, and some earlier devices). The result is a JPEG because MyGo's
// bitmap decoder reads JPEG and the rest of the app keeps covers as JPEG.
fun makeDecoder(): Decoder = AndroidDecoder()

private class AndroidDecoder : Decoder {
    override fun decodeJPEG(data: ByteArray, maxSide: Long): ByteArray {
        val limit = if (maxSide > 0) maxSide.toInt().coerceAtLeast(1) else 0
        val bitmap = decode(data, limit)
        val out = ByteArrayOutputStream()
        if (!bitmap.compress(Bitmap.CompressFormat.JPEG, 88, out)) {
            bitmap.recycle()
            throw IllegalStateException("could not encode the cover as JPEG")
        }
        bitmap.recycle()
        return out.toByteArray()
    }

    private fun decode(data: ByteArray, maxSide: Int): Bitmap {
        // ImageDecoder applies the picture's orientation and can scale while
        // it decodes, which keeps a 4K cover from taking 4K of memory.
        try {
            // createSource takes a direct buffer, not one on the Java heap.
            val buffer = ByteBuffer.allocateDirect(data.size)
            buffer.put(data)
            buffer.rewind()
            val source = ImageDecoder.createSource(buffer)
            return ImageDecoder.decodeBitmap(source) { decoder, info, _ ->
                decoder.allocator = ImageDecoder.ALLOCATOR_SOFTWARE
                if (maxSide > 0) {
                    val w = info.size.width
                    val h = info.size.height
                    val k = min(1.0, maxSide.toDouble() / max(w, h).toDouble())
                    if (k < 1.0) {
                        decoder.setTargetSize(
                            max(1, (w * k).toInt()),
                            max(1, (h * k).toInt()),
                        )
                    }
                }
            }
        } catch (e: Exception) {
            // Some devices' ImageDecoder lacks the HEIF codec but
            // BitmapFactory has one; and some covers are plain JPEG.
            val bmp = BitmapFactory.decodeByteArray(data, 0, data.size)
                ?: throw IllegalStateException("the system could not decode this picture", e)
            if (maxSide <= 0 || max(bmp.width, bmp.height) <= maxSide) return bmp
            val k = maxSide.toDouble() / max(bmp.width, bmp.height).toDouble()
            val scaled = Bitmap.createScaledBitmap(
                bmp,
                max(1, (bmp.width * k).toInt()),
                max(1, (bmp.height * k).toInt()),
                true,
            )
            if (scaled !== bmp) bmp.recycle()
            return scaled
        }
    }
}
