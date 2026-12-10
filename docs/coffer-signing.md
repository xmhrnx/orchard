# Local release signing with Coffer

Use Orchard and Coffer on the **same computer**. Open and unlock Coffer.
In its app entry, use **Connect Orchard** to approve the build variables
below and copy a one-use pairing code. In Orchard, open the matching Git
checkout and choose **Giode tools → Connect Coffer**. Paste the code before
its three-minute expiry. Pairing follows the Git fetch remote, so another
checkout of the same remote uses the same pairing without selecting a vault
location or copying signing files. If you replace a Coffer mapping rather
than editing it, create a new pairing so Coffer can approve the replacement.

Select targets in **Build targets**, then choose **Giode tools → Build signed
with Coffer**. Review the checkout and targets before confirming. Ordinary
**Build** is unchanged and does not request anything from Coffer. Completed
signed artifacts appear in a new folder under `dist/signed/`. Check the task
console for the path and stop the task there if needed.

## Android APK and App Bundle

- Approve `GIODE_KEYSTORE_PASS` in Coffer. For an existing upload or release
  key, also approve `ANDROID_KEYSTORE_BASE64` and, if its alias isn't
  `release`, `ANDROID_KEY_ALIAS`.
- For a **new** app with no release key, use **Giode tools → Create
  keystore.release**. Orchard uses the approved password to create a PKCS#12
  keystore outside the Git checkout and won't overwrite an existing key.
  **Show release keystore folder** takes you to it. Back up that file in
  Coffer and keep using it for updates. You can then approve its base64 mapping
  to use the same key on another machine. Coffer's pairing protocol is
  read-only, so Orchard cannot import a key into the vault for you.
- Install the Android SDK, build-tools and a full JDK. Orchard uses Giode to
  build, then replaces the temporary debug signature and verifies the result
  with Android SDK/JDK tools. The upload-key password is passed only in the
  signing process's environment, not in command arguments.

## Apple device and distribution builds

Run these on a Mac with Xcode. In Coffer, use its certificate install action
to install the signing identities on that Mac. This is per identity, not per
checkout. Orchard does not export Apple private keys from Coffer or change
Keychain trust settings.

- For an **iOS device IPA**, approve `BUILD_PROVISION_PROFILE_BASE64` for
  that app's bundle ID. For Giode apps with a share extension, also approve
  `IOS_SHARE_PROFILE_BASE64` for the extension. The matching **Apple
  Development** or **Apple Distribution** identity must already be in
  Keychain. The profile determines device or distribution eligibility; a
  Developer ID certificate is not an iOS identity. Orchard doesn't upload
  the IPA to the App Store.
- For a **macOS app or DMG outside the App Store**, install a **Developer ID
  Application** identity. Orchard selects it automatically if exactly one
  valid identity is available. For more than one, approve
  `GIODE_MACOS_IDENTITY` with the exact name or certificate fingerprint.
  Approve `APP_STORE_CONNECT_API_KEY_BASE64`,
  `APP_STORE_CONNECT_API_KEY_ID` and `APP_STORE_CONNECT_ISSUER_ID` for a
  team API key allowed to notarize. Orchard checks the signature, waits for
  Apple to accept notarization, and staples and validates the ticket before
  publishing. The signed DMG uses a standard Applications link layout.
  If the project specifies the legacy `macos.notary_id` setting, remove
  it for this workflow to avoid Giode's separate password-based notarization.
  App Store packaging is not part of the Coffer build action.

Orchard saves the pairing in the OS credential store. Signing values are
requested only when needed and not stored in the repository. Temporary
provisioning profiles and signing files are removed when the task finishes,
fails or is stopped. Only use signed builds for checkouts you trust. To remove
the pairing locally, use **Forget Coffer pairing**. To revoke Orchard's
access from the vault, disconnect it in Coffer.

[Coffer–Orchard protocol](https://github.com/xmhrnx/coffer/blob/main/docs/orchard-protocol.md)
