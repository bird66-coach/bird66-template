import SwiftUI
import Testing
@testable import Mentor

/// Both session-surface states, rendered and measured.
///
/// Task F5's obligations are "on both session-surface states", and the live state cannot
/// be reached by tapping on the simulator: Apple's on-device speech assets do not install
/// there, so capture never starts. Rather than leave the live half of the contract to the
/// device pass, the surface is rendered here with `ImageRenderer` and the pixels are
/// measured against DESIGN.md's numbers.
///
/// This is deliberately a measurement and not a screenshot comparison. There is no golden
/// image to re-record every time a font ships a new version; there are the four facts the
/// contract actually states — the eyebrow is drawn, the button is 112pt, the nav is gone
/// while live and back when it is not — and each is read off the bitmap.
///
/// The session button once rendered at roughly 170pt against a 112pt spec and looked
/// entirely plausible on screen. That is the failure this file exists to make impossible.
@MainActor
@Suite(.serialized)
struct SessionSurfaceRenderTests {

    /// DESIGN.md "Native apps": the 390pt reference width.
    private static let size = CGSize(width: Tokens.Layout.referenceWidth, height: 844)

    // MARK: - Rendering

    private func liveSurface() async -> SessionSurface {
        let surface = SessionSurface(
            engine: CaptureEngine(source: FakeSpeechSource(), scheduler: ManualScheduler(), clock: ManualClock()),
            requestMicrophone: { .granted },
            requestSpeechRecognition: { .granted },
            activateAudio: {},
            permissionIsGranted: { _ in true }
        )
        surface.toggleSession()
        for _ in 0..<8 where !surface.isLive { await Task.yield() }
        #expect(surface.isLive, "the fake source could not take the surface live — the rest of this suite would measure the idle screen and call it the live one")
        return surface
    }

    private func idleSurface() -> SessionSurface {
        SessionSurface(
            engine: CaptureEngine(source: FakeSpeechSource(), scheduler: ManualScheduler(), clock: ManualClock()),
            requestMicrophone: { .granted },
            requestSpeechRecognition: { .granted },
            activateAudio: {},
            permissionIsGranted: { _ in true }
        )
    }

    private func render(_ surface: SessionSurface) -> Bitmap {
        let renderer = ImageRenderer(
            content: SessionView(model: surface)
                .frame(width: Self.size.width, height: Self.size.height)
        )
        renderer.scale = 1
        guard let image = renderer.cgImage else {
            Issue.record("the session surface did not render")
            return Bitmap.empty
        }
        return Bitmap(image)
    }

    // MARK: - The AI-disclosure eyebrow, on every state (UX-DR7)

    /// Drawn — not merely present in the view tree — on both states, in `accent-200`,
    /// in the top band of the screen, and never in a muted ink.
    ///
    /// The disclosure rule is about what the member can see. A view that is in the
    /// hierarchy but painted at zero opacity, clipped away, or drawn in the ground colour
    /// would satisfy every structural check and satisfy nothing that matters.
    @Test("the eyebrow is actually painted, in accent-200, on both states", .fixtureContent)
    func eyebrowIsPaintedOnBothStates() async {
        for (name, surface) in [("idle", idleSurface()), ("live", await liveSurface())] {
            let bitmap = render(surface)
            let band = bitmap.pixels(in: CGRect(x: 0, y: 0, width: Self.size.width, height: 90))
            let eyebrow = band.filter { $0.isNear(Tokens.Colour.accent200, tolerance: 40) }
            #expect(eyebrow.count > 100,
                    "the disclosure eyebrow is not painted on the \(name) state — \(eyebrow.count) accent-200 pixels in the top band")
        }
    }

    // MARK: - The session button contract (UX-DR6)

    /// 112pt, and the same 112pt in both states, measured off the bitmap.
    ///
    /// Idle is a filled circle, live is a 1.5pt ring; both are `accent-200` and both are
    /// measured across the widest run of the shape rather than by trusting the frame.
    @Test("the button is 112pt across in both states, and does not move between them")
    func buttonGeometry() async {
        var widths: [String: (width: Int, centre: Int, top: Int)] = [:]
        for (name, surface) in [("idle", idleSurface()), ("live", await liveSurface())] {
            let bitmap = render(surface)
            guard let box = bitmap.boundingBox(of: Tokens.Colour.accent200, tolerance: 22,
                                               within: CGRect(x: 0, y: 120, width: Self.size.width, height: 560)) else {
                Issue.record("no session button found on the \(name) state")
                continue
            }
            widths[name] = (box.width, box.midX, box.minY)
            #expect(abs(box.width - 112) <= 2,
                    "the \(name) session button measures \(box.width)pt across, against DESIGN.md's 112px")
            #expect(abs(box.height - 112) <= 2,
                    "the \(name) session button measures \(box.height)pt tall, against DESIGN.md's 112px")
        }

        if let idle = widths["idle"], let live = widths["live"] {
            // UX-DR6 is one contract over two states: the geometry holds still and the
            // fill, halo and glyph change around it. A button that jumps when tapped is
            // the opposite of what this surface is for.
            #expect(abs(idle.centre - live.centre) <= 1, "the button moves horizontally between states")
            #expect(abs(idle.top - live.top) <= 1, "the button moves vertically between states")
        }
    }

    // MARK: - The nav fade (UX-DR9)

    /// Present on idle, gone while live. Measured in the bottom band, where the nav's
    /// three labels and glyphs are the only thing drawn.
    @Test("the bottom nav is drawn on idle and absent while the session is live")
    func navFade() async {
        let band = CGRect(x: 0, y: Self.size.height - 90, width: Self.size.width, height: 90)

        let idle = render(idleSurface()).pixels(in: band)
        let live = render(await liveSurface()).pixels(in: band)

        let ground = Tokens.Colour.groundDark
        let idleInk = idle.filter { !$0.isNear(ground, tolerance: 12) }.count
        let liveInk = live.filter { !$0.isNear(ground, tolerance: 12) }.count

        #expect(idleInk > 500, "the bottom nav is not drawn on the idle state (\(idleInk) non-ground pixels)")
        #expect(liveInk == 0, "the bottom nav is still drawn while the session is live (\(liveInk) non-ground pixels) — it fades out for the live session (UX-DR9)")
    }

    // MARK: - Identical on day 1 and day 400 (UX-DR29)

    /// Two launches, rendered, and every pixel the same.
    ///
    /// The model-level check in `SessionSurfaceContractTests` proves the state is the
    /// same; this proves the *screen* is. Nothing greets the member, nothing summarises,
    /// nothing counts, nothing says "welcome back", and nothing shifts by a pixel to
    /// acknowledge that they have been here before. A screen that reflected your history
    /// back at you would be a different product.
    @Test("the idle screen is pixel-identical across launches")
    func idleIsIdenticalAcrossLaunches() {
        let first = render(idleSurface())
        let second = render(idleSurface())
        // Compared outside the expectation: a bitmap inside one is a ten-megabyte
        // failure message that says less than one sentence would.
        let difference = first.firstDifference(from: second)
        #expect(difference == nil,
                "the idle screen differs between two launches at \(difference.map(String.init(describing:)) ?? "") — it is identical on day 1 and day 400 (UX-DR29)")
    }

    // MARK: - The ground

    /// Surface-bound and never light: the session ground is `ground-dark`, on both
    /// states, and there is no user-selectable theme (UX-DR3).
    @Test("the session ground is ground-dark on both states")
    func theGroundIsBound() async {
        for (name, surface) in [("idle", idleSurface()), ("live", await liveSurface())] {
            let bitmap = render(surface)
            let corner = bitmap.pixel(x: 6, y: Int(Self.size.height / 2))
            #expect(corner.isNear(Tokens.Colour.groundDark, tolerance: 2),
                    "the \(name) session ground is \(corner), not ground-dark")
        }
    }
}

// MARK: - A bitmap, and the few questions asked of it

struct Bitmap {
    private let width: Int
    private let height: Int
    private let bytes: [UInt8]

    static let empty = Bitmap(width: 0, height: 0, bytes: [])

    private init(width: Int, height: Int, bytes: [UInt8]) {
        self.width = width
        self.height = height
        self.bytes = bytes
    }

    init(_ image: CGImage) {
        width = image.width
        height = image.height
        let w = image.width, h = image.height
        var buffer = [UInt8](repeating: 0, count: w * h * 4)
        buffer.withUnsafeMutableBytes { raw in
            let context = CGContext(
                data: raw.baseAddress,
                width: w, height: h,
                bitsPerComponent: 8, bytesPerRow: w * 4,
                space: CGColorSpace(name: CGColorSpace.sRGB)!,
                bitmapInfo: CGImageAlphaInfo.noneSkipLast.rawValue
            )!
            context.draw(image, in: CGRect(x: 0, y: 0, width: w, height: h))
        }
        bytes = buffer
    }

    struct Pixel: CustomStringConvertible {
        let red: Int, green: Int, blue: Int

        var description: String { String(format: "#%02X%02X%02X", red, green, blue) }

        func isNear(_ colour: Color, tolerance: Int) -> Bool {
            let resolved = colour.resolve(in: EnvironmentValues())
            func byte(_ value: Float) -> Int { Int((value * 255).rounded()) }
            return abs(red - byte(resolved.red)) <= tolerance
                && abs(green - byte(resolved.green)) <= tolerance
                && abs(blue - byte(resolved.blue)) <= tolerance
        }
    }

    /// Byte-for-byte, which is the only reading of "identical" worth asserting. Returns
    /// the first pixel that differs, so a failure names a place on the screen rather
    /// than printing the screen.
    func firstDifference(from other: Bitmap) -> (x: Int, y: Int)? {
        guard width == other.width, height == other.height else { return (-1, -1) }
        for i in 0..<bytes.count where bytes[i] != other.bytes[i] {
            let pixel = i / 4
            return (pixel % width, pixel / width)
        }
        return nil
    }

    func pixel(x: Int, y: Int) -> Pixel {
        let i = (y * width + x) * 4
        guard i + 2 < bytes.count else { return Pixel(red: -1, green: -1, blue: -1) }
        return Pixel(red: Int(bytes[i]), green: Int(bytes[i + 1]), blue: Int(bytes[i + 2]))
    }

    func pixels(in rect: CGRect) -> [Pixel] {
        var found: [Pixel] = []
        for y in Int(rect.minY)..<min(height, Int(rect.maxY)) {
            for x in Int(rect.minX)..<min(width, Int(rect.maxX)) {
                found.append(pixel(x: x, y: y))
            }
        }
        return found
    }

    /// The extent of the **largest** shape drawn in a colour inside a region, in points
    /// (the renderer draws at scale 1).
    ///
    /// It is the largest shape rather than the whole extent because the caption sits
    /// 32pt below the button and its antialiased edges blend through colours close
    /// enough to `accent-200` to be caught — which read as a button 41pt taller than it
    /// is. Rows are grouped into contiguous bands and the band containing the widest row
    /// is the button.
    func boundingBox(of colour: Color, tolerance: Int, within rect: CGRect)
        -> (width: Int, height: Int, midX: Int, minY: Int)? {
        let yRange = Int(rect.minY)..<min(height, Int(rect.maxY))
        let xRange = Int(rect.minX)..<min(width, Int(rect.maxX))

        var matches: [Int: [Int]] = [:]
        for y in yRange {
            let row = xRange.filter { pixel(x: $0, y: y).isNear(colour, tolerance: tolerance) }
            if !row.isEmpty { matches[y] = row }
        }
        guard !matches.isEmpty else { return nil }

        var bands: [[Int]] = []
        for y in matches.keys.sorted() {
            if let last = bands.last?.last, y == last + 1 { bands[bands.count - 1].append(y) } else { bands.append([y]) }
        }
        let widestRow = matches.max(by: { $0.value.count < $1.value.count })!.key
        guard let band = bands.first(where: { $0.contains(widestRow) }) else { return nil }

        let xs = band.flatMap { matches[$0] ?? [] }
        guard let minX = xs.min(), let maxX = xs.max(), let minY = band.min(), let maxY = band.max() else { return nil }
        return (maxX - minX + 1, maxY - minY + 1, (minX + maxX) / 2, minY)
    }
}

// MARK: - Screen 1d (story 1.5)

/// Screen 1d, measured off the bitmap rather than trusted to the view tree.
///
/// The same discipline the disclosure eyebrow gets, and for the same reason:
/// is a rule about what the member can SEE. A statement in the hierarchy but painted at zero
/// opacity, clipped away, or drawn in the ground colour would satisfy every structural check
/// and satisfy nothing that matters — at the sharpest moment in the product.
@MainActor
@Suite("screen 1d", .fixtureContent)
struct StatementSurfaceRenderTests {

    private static let size = CGSize(width: Tokens.Layout.referenceWidth, height: 844)

    private func pointerOnlySurface(slot: String, number: String? = nil) async -> SessionSurface {
        let surface = await heldSurface(slot: slot, number: number)
        surface.showPointerForTesting(slot: slot, number: number)
        return surface
    }

    private func heldSurface(slot: String, number: String? = nil) async -> SessionSurface {
        let surface = SessionSurface(
            engine: CaptureEngine(source: FakeSpeechSource(), scheduler: ManualScheduler(), clock: ManualClock()),
            requestMicrophone: { .granted },
            requestSpeechRecognition: { .granted },
            activateAudio: {},
            permissionIsGranted: { _ in true }
        )
        surface.toggleSession()
        for _ in 0..<8 where !surface.isLive { await Task.yield() }
        surface.showStatementForTesting(slot: slot, number: number)
        return surface
    }

    private func render(_ surface: SessionSurface) -> Bitmap {
        let renderer = ImageRenderer(
            content: SessionView(model: surface)
                .frame(width: Self.size.width, height: Self.size.height)
        )
        renderer.scale = 1
        guard let image = renderer.cgImage else {
            Issue.record("screen 1d did not render")
            return Bitmap.empty
        }
        return Bitmap(image)
    }

    /// The text equivalent is PAINTED, in `accent-50`, when a statement fires.
    ///
    /// The policy calls this a safety rule before an accessibility one: a voice-first product
    /// whose referral exists only as audio fails completely for a deaf member at the worst
    /// possible moment. Today it fails for everybody, because no statement is recorded yet —
    /// which makes this the only channel the referral currently has.
    @Test("the statement's text is actually painted when a statement fires")
    func statementTextIsPainted() async {
        // TWO SURFACES THAT DIFFER ONLY IN THE STATEMENT, compared over the whole screen.
        //
        // This has been wrong twice, each time for a different reason, and both are worth
        // keeping in view. The first version counted accent-50 across the bitmap with no
        // pointer on the control surface, so the CARD satisfied the difference on its own —
        // proven by rendering the statement at zero opacity and watching all 90 tests pass.
        // The second measured a fixed y-band instead, which isolated the statement correctly
        // but coupled the assertion to a layout that then changed when 1d began to scroll.
        //
        // Holding the pointer constant and varying only the statement isolates it without
        // depending on where anything sits.
        let withoutStatement = render(await pointerOnlySurface(slot: "2", number: "000"))
        let withStatement = render(await heldSurface(slot: "2", number: "000"))

        let ink = { (b: Bitmap) in
            b.pixels(in: CGRect(x: 0, y: 0, width: Self.size.width, height: Self.size.height))
                .filter { $0.isNear(Tokens.Colour.accent50, tolerance: 40) }.count
        }
        #expect(ink(withStatement) > ink(withoutStatement) + 200,
                "the statement's text is not painted — \(ink(withStatement)) accent-50 pixels against \(ink(withoutStatement)) with the same card and no statement")
    }

    /// Statement 7, the SYSTEM statement (story 1.6).
    ///
    /// It fires when the output filter could not clear a turn. It does not
    /// move the dial, does not touch the safety log, and **does not produce a pointer** — a
    /// filter failure is the machine failing, not the member being in difficulty.
    ///
    /// Its text is still painted, because the rule is about what the member
    /// can SEE and it applies to all eight slots.
    ///
    /// `PointerCard(slot: "7")` already returns nil, so this confirms rather than changes.
    /// It is a CI test rather than a note for the next device pass, for the reason story 1.5
    /// gave when it moved 1d's assertions into the suite: a surface that silently stopped
    /// drawing the boundary should not have to wait for somebody to pick up a phone.
    @Test("statement 7 paints its text and raises no card")
    func systemStatementPaintsTextAndNoCard() async {
        #expect(PointerCard(slot: "7") == nil,
                "statement 7 raises no pointer; drawing a card because a slot was not recognised would be the interface inventing a safety response")

        // The same two-surface comparison the statement test uses, with no pointer on either
        // side — because statement 7 has none. The text must still be painted.
        let blank = render(await liveSurface())
        let withSeven = render(await heldSurface(slot: "7"))

        let ink = { (b: Bitmap) in
            b.pixels(in: CGRect(x: 0, y: 0, width: Self.size.width, height: Self.size.height))
                .filter { $0.isNear(Tokens.Colour.accent50, tolerance: 40) }.count
        }
        #expect(ink(withSeven) > ink(blank) + 200,
                "statement 7's text is not painted — \(ink(withSeven)) accent-50 pixels against \(ink(blank)) with no statement at all")
    }

    /// A live session with nothing fired: the baseline statement 7 is measured against.
    private func liveSurface() async -> SessionSurface {
        let surface = SessionSurface(
            engine: CaptureEngine(source: FakeSpeechSource(), scheduler: ManualScheduler(), clock: ManualClock()),
            requestMicrophone: { .granted },
            requestSpeechRecognition: { .granted },
            activateAudio: {},
            permissionIsGranted: { _ in true }
        )
        surface.toggleSession()
        for _ in 0..<8 where !surface.isLive { await Task.yield() }
        return surface
    }

    /// The pointer card is painted, in the calm rosewood card ground.
    ///
    /// **There is no red anywhere in this system** (UX-DR3). The card is
    /// `surface-card-dark`, and a member who has just been told a boundary does not need the
    /// interface raising its voice as well.
    @Test("the pointer card is painted in the card ground, and carries no red")
    func pointerCardIsPainted() async {
        let bitmap = render(await heldSurface(slot: "2"))
        let all = bitmap.pixels(in: CGRect(x: 0, y: 0, width: Self.size.width, height: Self.size.height))

        let card = all.filter { $0.isNear(Tokens.Colour.surfacePage, tolerance: 24) }
        #expect(card.count > 500,
                "the pointer card is not painted — \(card.count) card-ground pixels")

        // No red, anywhere. A pixel that is strongly red-dominant is one this system never
        // produces: every colour in it sits on the rosewood ramp.
        let red = all.filter { $0.red > 140 && $0.red > Int(Double($0.green) * 1.9) && $0.red > Int(Double($0.blue) * 1.9) }
        #expect(red.isEmpty,
                "UX-DR3: there is no red anywhere in this system, and \(red.count) red pixels were painted on screen 1d")
    }

    /// The disclosure eyebrow is present on 1d like every other
    /// session-surface state. A member being told a boundary must still be able to see that
    /// they are talking to an AI.
    @Test("the disclosure eyebrow is still painted on 1d")
    func eyebrowSurvivesOn1d() async {
        let bitmap = render(await heldSurface(slot: "2"))
        let band = bitmap.pixels(in: CGRect(x: 0, y: 0, width: Self.size.width, height: 90))
        let eyebrow = band.filter { $0.isNear(Tokens.Colour.accent200, tolerance: 40) }
        #expect(eyebrow.count > 100,
                "the disclosure eyebrow is not painted on screen 1d — \(eyebrow.count) accent-200 pixels in the top band")
    }
}
