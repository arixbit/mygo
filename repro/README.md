# iOS inset probe

Copy this directory to `examples/insetprobe` in a clean checkout of egoist/mygo. Run the repository's own CLI from that root on a Mac with Xcode selected.

```sh
GOWORK=off go run ./cmd/mygo build -platform ios examples/insetprobe
```

The example requests an unsigned device build. Sign for a test device using a development identity you control. Use a fresh process for each case. Leave the standard safe-area layout intact.

* With both constants true, the first window is created hidden and immediately shown. Start upright and check that the large **Insets** title is visible. Without scrolling, tap **Landscape**. Compare the orange stripe to the lower edge of the navigation bar and read the reported Top. Return to portrait. Scroll down and back up to verify that the title collapses and expands. Also push and pop before rotating.
* With only `showImmediately` false, the default window presentation path is used. Check for the native title on the first frame, then push and return.
* With both constants false, no system navigation bar is requested. Compare the top edge of the stripe after rotating on the parent of #3774 and on the merge.

This is a reduced, interactive Go example. The measurements were taken with an automated companion using the same layout and router operations, with UIKit observation and screenshot markers added. No player or video is required.
