# LunarPatcher

An unofficial Windows customizer for Lunar Client. Version **1.7.6**.

LunarPatcher is a **patch-only application**. Select an appearance, optionally enable Roblox, click Apply, and then close LunarPatcher. Roblox browsing and game launching happen **inside Lunar Client**, not in the patcher.

## Features

- Ads Only, Clean Layout, Sakura, and Custom Color modes
- Full friends panel, Quick Play, and Updates page in the clean layout
- Optional **Roblox** workspace in Lunar: an integrated navigation sidebar (Home, Discover, Friends, Messages, Avatar, Marketplace, Communities, Trades, and Settings), official Roblox website browsing, game search, and locally saved page shortcuts
- Back, Forward, Reload, Home, URL, and Open in Browser controls in Lunar
- Official Roblox Player protocol handoff for game launches, via Windows
- Verified backups, restoration, version-aware safety checks, and GitHub Releases auto-updates for LunarPatcher

## Setup

1. Install LunarPatcher from the GitHub Releases page.
2. Fully close Lunar Client (including the system tray).
3. Choose a mode and enable **Roblox website in Lunar** if desired.
4. Click **Apply changes**, then launch Lunar from its normal shortcut.
5. Select the Roblox icon on **Lunar's left sidebar** to browse the actual Roblox website.

**To switch themes or disable Roblox**, close Lunar and reapply. Restore Original returns the verified original launcher files. Patching Lunar's signed EXE invalidates its original signature.

## Roblox browser architecture

The installer modifies the ASAR with a small React route, an isolated Electron `BrowserView` in Lunar's main process, and a restricted preload IPC bridge. We use a native browser surface rather than an iframe; ordinary iframes may be blocked by Roblox's framing restrictions. The real site controls its own features and login flow.

- The remote Roblox page runs with `nodeIntegration:false`, `contextIsolation:true`, `sandbox:true`, and `webSecurity:true`.
- The browser is isolated in the `persist:lunarpatcher-roblox` session. LunarPatcher never collects Roblox cookies, credentials, or account data.
- Only HTTPS URLs on `roblox.com` and its subdomains are allowed in this view. Roblox Player protocol requests use Windows' registered handler. No external programs or DLLs are injected.
- Browser permissions (camera, microphone, etc.) default to denied. Some Roblox features may need the system browser.
- The browser view detaches when leaving the Roblox tab. Opening the external-browser button is always available as a fallback.
- Roblox's website can change its behavior or decline an embedded login. Game handoff is not guaranteed until tested with an installed Roblox Player on Windows.

## Development

Requirements: Go, Node.js 22+, and Windows for the released installer.

```bash
cd engine && go test ./...
cd .. && npm run test:smoke
```

The GitHub Actions release job builds an Electron NSIS installer when a new commit is pushed to `main`, and publishes its `latest.yml` for auto-updates.

## Limitations

This is unofficial and is not affiliated with Roblox or Lunar Client. The patcher depends on internal Electron/React implementation details and deliberately refuses unknown signatures. The available 3.7.31 and 3.7.32 fixtures and user-supplied stock 3.7.34-ow, 3.7.36-ow, 3.7.37-ow, 3.7.38-ow, and 3.7.40-ow ASAR files passed local patch tests. User-supplied launcher archives are not redistributed. Real Windows runtime behavior, Roblox sign-in, and game joining still require installation testing.

## Lunar for Roblox reference

The third-party repository [`chiikabu/lunar-for-roblox-decompiled`](https://github.com/chiikabu/lunar-for-roblox-decompiled) was used **only as a functional feature inventory**. Its README identifies the source as proprietary Moonsworth/Overwolf material. No decompiled application code, native binaries, proprietary icons, or assets are bundled or copied.

This version is **not** a 1:1 recreation of Lunar for Roblox 1.0.16. It preserves the Minecraft Lunar Client launcher and adds an original Roblox workspace that works through official Roblox pages. The decompiled application is a standalone Electron product with its own IPC controllers, backend services, native components, and account/session infrastructure; directly transplanting those into Minecraft Lunar is not equivalent to adding a sidebar route.

Unsupported here: native isolated Roblox client instances, separate authenticated account sessions, FastFlags/FPS modifications, macros, native avatar/marketplace checkout, capture/overlay services and custom game versions. No fake switches for these features are displayed. Roblox login occurs through the official Roblox website in an isolated browser session. The OS-installed Roblox Player is responsible for game joins.

## Lunar 3.7.34-ow compatibility (v1.7.1)

The ad-renderer guard and homepage JSX changed in 3.7.34-ow. This update detects the new guard and checks the new home layout explicitly before modifying it. In Clean Layout, Sakura, and Custom Color, it:

- Disables the recognized ad slot renderer and removes ad-only containers from the Home panel.
- Moves the real native Quick Play shelf under the Launch panel, followed by shortcut buttons.
- Displays Lunar's existing friends component as a full-width list in the right column.
- Moves the original news renderer into a dedicated Updates route and removes it beneath the Launch button.
- Preserves the optional Roblox route and its restricted Electron browser bridge.

Ads Only disables the recognized ad renderer but otherwise keeps Lunar's original home layout. All four modes with Roblox on/off were tested against the user-provided 3.7.34 ASAR, including renderer syntax checks and fail-closed regression cases. Actual Windows UI startup was not verified; modifying the signed Lunar executable invalidates its code signature.

## Roblox interface and Play handoff (v1.7.2)

- The official Roblox site fills the Lunar content area with no second sidebar, address bar or search header.
- An optional, narrowly scoped trusted-click hook activates on public Roblox game details pages only. Clicking the website's Play control sends `roblox://experiences/start?placeId=...` to the OS-installed player instead of the Electron webview's misleading installer dialog.
- No credential, cookie, session-token or private server authentication data is read. The Player needs to be installed and signed in. Private-server joins may need the system browser.
- When the OS cannot handle a Roblox URI, open the same game in the default browser so Roblox's normal browser-to-player integration can be used.
- A remote site and game launch cannot be end-to-end tested from this build environment; verify Windows' registered Roblox protocol and an actual game join before considering it confirmed.

## Lunar 3.7.36-ow compatibility (v1.7.3)

- Recognizes the newly renamed 3.7.36 home route (`tq`) and its native launch panel, news, friends, Quick Play and home advertising slots.
- Clean Layout, Sakura and Custom Color move news to Updates, preserve Lunar's launch controls, render the actual Quick Play component and shortcuts below Launch, expand the real friends list, and remove the ad-only homepage containers. Ads Only retains Lunar's original homepage structure while disabling the recognized ad slot renderer.
- The optional in-Lunar Roblox route is updated for the new sidebar and route names. The patcher's desktop window remains patch-only.
- All four modes, with and without Roblox, were tested against the supplied 3.7.36 archive, including patched JavaScript syntax checks and negative signature-change tests; a synthetic fixture exercises the adapter in CI. **Runtime appearance and Roblox game launching on Windows are not verified.**
- Reapply from a known-clean verified backup after updating LunarPatcher; if the backup cannot be verified, use the official Lunar installer to restore a clean launcher before applying. Do not directly replace the original ASAR with one from another version.

## Lunar 3.7.37-ow compatibility (v1.7.4)

- Detects the 3.7.37 home route (`$K`), news (`_K`), native server Quick Play (`UK`), friends (`KG`) and redesigned right ad column.
- For Clean Layout, Sakura, and Custom Color, removes both native ad containers, expands the original friends panel, moves Quick Play and shortcuts beneath Launch, and moves news to Updates without changing the game launch component.
- For Ads Only, disables the recognized ad renderer while leaving the original layout intact.
- Updates the Roblox sidebar route injection for the renamed 3.7.37 renderer, leaving the existing secure BrowserView bridge intact.
- ASAR-level tests passed all eight combinations (four modes × Roblox off/on) against the user-uploaded `app(6).asar` (3.7.37-ow). The changed JavaScript bundles pass `node --check`, and synthetic and deliberately damaged signatures fail closed. Uploaded proprietary ASAR fixtures are not committed to this repository.
- Actual Windows launcher startup, visual appearance, and Roblox game joining remain unverified until the installed launcher is tested on a Windows machine. Preserve version-matched verified backups; do not transplant an ASAR from a different Lunar build.

## Lunar 3.7.38-ow compatibility (v1.7.5)

- Supports the user-provided `app(7).asar` (Lunar 3.7.38-ow); this proprietary archive is not redistributed.
- Recognizes the renamed `mq` homepage, `gK` launch hero, `MK` news feed, `iq` Quick Play component, `sK` friends list, and the changed advertising column.
- For Clean Layout, Sakura and Custom Color, removes the homepage advertising containers, displays Lunar's actual friends component in list mode, places Quick Play and shortcuts beneath the original Launch panel, and moves native announcements to the Updates tab.
- For Ads Only, preserves the original homepage structure and disables only the recognized ad slot renderer.
- Updates the optional Roblox sidebar route for the renamed React router and retains the existing isolated browser bridge.
- Eight patch combinations (four modes × Roblox off/on), source-level negative signature tests, Go tests, Electron/Roblox/updater smoke tests, and generated JavaScript syntax checks pass locally. Actual Windows startup, visuals, Roblox website login and joining games still need verification.
- Verified version-matched backup and restore behavior is unchanged; do not transplant `app.asar` archives from other Lunar builds.


## Lunar 3.7.40-ow compatibility (v1.7.6)

- Supports the user-provided `app(8).asar` (Lunar Client 3.7.40-ow). The proprietary archive is **not** redistributed.
- The homepage JSX and news/quick-play/friends/ads names changed. An explicit, bounded 3.7.40 adapter keeps the launch panel and its controls intact while moving Quick Play and shortcuts below Launch, displaying Lunar's native friends list on the right, and moving news to Updates.
- Lunar moved the ad slot component from `dist/assets/use-show-ad.js` to `dist/assets/use-page-search-keybind.js`. The patch engine detects and patches exactly one supported guard. It refuses unrecognized changes.
- Ads Only intentionally leaves the homepage composition intact. Clean Layout, Sakura and Custom Color use the revised homepage adapter.
- Optional Roblox sidebar injection now recognizes the 3.7.40 route and React/JSX symbols. The existing restricted BrowserView bridge is preserved.
- All eight mode/Roblox combinations passed file-level tests against the uploaded archive, and the transformed JavaScript passed `node --check`. A synthetic homepage test runs in CI; intentionally changed friends, ad and news signatures fail closed. Real Windows startup and Roblox game joining remain unverified.
- The patcher's Go engine version string is now synchronized with the Electron package version; it was previously stale.


## Terminal launching (Lunar Client 3.8.2+ where native launch arguments are supported)

Use the bundled engine in your LunarPatcher installation under `resources/engine/LunarPatcherEngine.exe`. This works independently of the patcher GUI and uses Lunar's own launch route. No credentials are copied and no game process is started directly.

PowerShell (adjust installation path if needed):

```powershell
$engine = "$env:LOCALAPPDATA\Programs\LunarPatcher\resources\engine\LunarPatcherEngine.exe"
& $engine -launch
& $engine -launch -profile "My 1.8.9"
& $engine -launch -profile "My 1.8.9" -server "hypixel.net"
& $engine -launch -show-window
```

CMD:

```cmd
"%LOCALAPPDATA%\Programs\LunarPatcher\resources\engine\LunarPatcherEngine.exe" -launch -profile "My 1.8.9"
```

Use `-dir "C:\path\to\Lunar Client"` for a non-default Lunar installation. Profile names/IDs are resolved by Lunar; the default is its currently selected profile. The request is handed off to Lunar, so success means the process was started, not that Minecraft has finished loading. Login prompts and other native confirmation dialogs still apply. Avoid sending a second request while Lunar is still initializing.
