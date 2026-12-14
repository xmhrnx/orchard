# Local release signing with Coffer

Pair Orchard and Coffer **once on the same computer**. Open and unlock Coffer,
then choose **Settings → Connect Orchard → Pair Orchard**. In Orchard,
click the **Coffer** status button in the sidebar and paste the one-time code.
**Connected** means Coffer accepted the saved token, not just that Orchard
has a saved code. Orchard checks again periodically and on request. If you
paired with the old per-repository protocol, pair once more with Coffer v2.

Open a Git checkout and select targets in **Build targets**. After Coffer
connects, **Build signed** appears next to **Build** in the project toolbar. Orchard discovers the Coffer app from the actual fetch remote and
the `app.id` in `giode.toml`. The bundle ID can distinguish apps sharing a
remote or match an existing unlinked Coffer app. You do not pair each app,
point Orchard at a vault path, or approve individual variables. Keep Coffer
open and unlocked. Ordinary **Build** still does not request signing inputs.

Orchard requests only the inputs it needs from the matched app and its
profile's Globals. It recognizes native Coffer assets as well as existing CI
mappings. When there are multiple equivalent candidates, it fails rather than
signing with a guessed identity. Run signed builds only from trusted checkouts.

## Android APK and App Bundle

Store the existing release or upload keystore (for example a JKS or
`keystore.release`) and its password in Coffer. Orchard reads the file and
password directly, and identifies the signing alias if the keystore contains
only one private key. Existing mappings such as `ANDROID_KEYSTORE_BASE64`,
`GIODE_KEYSTORE_PASS` and `ANDROID_KEY_ALIAS` also work. A separate
`ANDROID_KEY_PASSWORD` mapping is supported for keys with a different password.

For a new release key, choose **Giode tools → Create keystore.release**.
Coffer must be unlocked and have a matching app. Coffer generates the
password, Orchard creates and opens the keystore with it, and Coffer saves
the keystore and password together. Orchard verifies these two entries in the
matched app’s **Secrets** before reporting success.

| Giode CI secret | Value |
| --- | --- |
| `ANDROID_KEYSTORE_BASE64` | The complete `keystore.release` file in standard base64 |
| `GIODE_KEYSTORE_PASS` | The password used to create and unlock that file |

Select these two entries in Coffer to publish them to GitHub. Current Coffer
versions also keep their native `ANDROID_KEYSTORE_PASSWORD` mapping. Giode’s
default workflow needs only the two names above. If the password write was
interrupted or the key was imported by an older Orchard version, run
**Create keystore.release** again. Orchard verifies the existing file and
adds the missing Giode password without rotating the key.

The next signed Android build retrieves
that same key from Coffer. Orchard does not overwrite a keystore or leave a
new local copy. If Coffer says the pairing is read-only, pair Orchard again
once using the updated Coffer app.

Reuse the same key for app updates. For keys created by older Orchard
versions, **Show release keystore folder** and **Copy generated keystore
password** still help you import the original key into Coffer.

The signed target needs the Android SDK, build-tools and a full JDK. Orchard
uses Giode to build, replaces the temporary signature using the selected
release key, then verifies the finished package.

## iOS and macOS

Run Apple builds on a Mac with Xcode. Orchard imports the selected Coffer
`.p12` into a temporary signing keychain and removes it when done. Its build
does not rely on a matching identity already being installed.

- **iOS device IPA** requires the provisioning profile and the corresponding
  Apple Development or Apple Distribution `.p12` in Coffer. Apps with a share
  extension also require its profile for the `.share` bundle ID. Orchard
  checks that the profile matches the bundle ID and its signing certificate.
- **macOS app or DMG** requires a Developer ID Application `.p12` and
  notarization credentials in Coffer. Orchard prefers an App Store Connect
  team API key. It also accepts `GIODE_NOTARY_ID` (Apple ID email) and
  `GIODE_NOTARY_PASS` (Apple app-specific password), as mappings or as named
  password items. `GIODE_NOTARY_TEAM_ID` is optional when the Coffer app or
  signing certificate supplies the team. Orchard passes the password through
  Apple's secure prompt and uses a profile in the temporary keychain.
  It verifies the signature, submits for notarization, and staples and verifies
  the ticket before publishing. Keep `macos.notary_id` out of the project
  configuration for this workflow, since Orchard handles notarization.

Finished artifacts go under `dist/signed/`. Orchard does not publish them
to the app stores. Signing files and private keys are staged outside the
checkout and cleaned up. To revoke the vault-wide token, disconnect Orchard
in Coffer. **Forget pairing** in Orchard removes the saved local token.

[Coffer–Orchard v2 protocol](https://github.com/xmhrnx/coffer/blob/main/docs/orchard-protocol.md)
