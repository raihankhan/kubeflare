# Kubeflare Project Plan

## Existing Tools & Patterns  
- **Context/Namespace Switching:**  Tools like *kubectx/kubens* are standard for switching kubeconfig contexts and namespaces【13†L172-L180】. Modern TUIs (e.g. Kubesnap) provide fuzzy-searchable context lists and allow quick namespace changes【6†L118-L127】. Kubeflare will unify these: a TUI context menu (press `/` to search) and namespace picker, ensuring minimal typing.  
- **TUI Dashboards:**  *k9s* is a good benchmark: it offers an interactive dashboard with live resource views, logs, port-forwards, and RBAC checks【12†L146-L154】【3†L27-L30】. Similarly, *Kubetui* (Rust-based) shows multi-namespace views, secrets/configmaps, and pod logs in real time【14†L366-L374】【14†L374-L382】. Kubeflare should adopt such patterns: e.g. list pods (with status), subviews for YAML/details, and built-in log viewers with search/filter.  
- **Utilities & Debugging:**  Existing container “toolbox” images (like `nicolaka/netshoot`) illustrate the idea of quick debug pods. Kubeflare will include a “Tools” menu to launch ephemeral debug pods (busybox, netshoot, curl, trivy, etc.) on demand. These should mount the current namespace and allow interactive shells.  
- **CLI Integration:**  Kubeflare will function as a `kubectl`-style plugin (e.g. via [krew](https://krew.sigs.k8s.io/)). Under the hood it will use Cobra for commands (the same framework kubectl uses) and the official Kubernetes client-go for API calls【44†L108-L116】. This matches industry practice (almost all Go K8s tools use Cobra + client-go【44†L108-L116】) and ensures familiar CLI behavior with autocompletion, flags, etc.  

## Architecture & Stack  
- **CLI Framework:** Use [Cobra](https://github.com/spf13/cobra) for the main command structure (e.g. `kubectl-flare` or `kf` root command)【44†L108-L116】. This provides subcommands (`context`, `namespace`, `secret`, etc.) and built-in shell completion. It ensures our CLI is consistent with Kubernetes tooling.  
- **Kubernetes Client:** Use *client-go* or controller-runtime under the hood for API interactions. For simple CRUD we’ll use client-go’s CoreV1 and related clients. For example, creating a ConfigMap/Secret is just `clientset.CoreV1().ConfigMaps(ns).Create(...)`【34†L132-L140】【34†L144-L146】. For context/namespace operations, use `clientcmd.NewNonInteractiveDeferredLoadingClientConfig` with `ConfigOverrides` to switch contexts and namespaces programmatically【48†L218-L226】【48†L275-L282】. This handles kubeconfig logic correctly without shelling out.  
- **TUI Library:** Build the interface with a modern Go TUI framework. Two strong options are **Bubble Tea** (by Charmbracelet) and **tview** (by Rivo). Bubble Tea uses an Elm-like `model–update–view` architecture which is very flexible and testable【26†L147-L156】, and has “bubbles” (components) like spinners, progress bars, tables and can be styled via Lip Gloss. *Tview* provides rich pre-built widgets (grids, lists, tables, forms) out of the box, with straightforward layout code. We may prototype in Bubble Tea for customizability (and CSS-style theming via Lip Gloss) but could use tview widgets for complex components (e.g. editable tables). In either case, separate UI logic (views) from business logic to keep code clean.  
- **Styling & Theme:** Use a consistent deep-purple-to-light-purple palette. Lip Gloss (for Bubble Tea) or tview’s color settings can define gradients and borders. For example, have dark purple headers and lighter purple highlights. We’ll use truecolor ANSI if available, or fall back to 256-color. The banner at startup will be ASCII art with a purple gradient (see **Banner Design** below). All text (titles, menus) should use bold or contrasting lighter purple for readability.  
- **Concurrency & Observability:** Most K8s calls will use the context-aware client and streams (e.g. logs). We’ll run any long-lived streams or watches in separate goroutines so the UI remains responsive. For example, tailing pod logs can use `go client.CoreV1().Pods(...).GetLogs(...).Stream(...)`. We’ll aggregate or multiplex these into the UI thread via channels. Instrumentation and error handling are vital: log all errors (optionally to stderr or a debug log file) and show error messages in the UI. The app should handle dropped connections (reconnect or show “disconnected” state) gracefully.  
- **Metrics Integration:** If the cluster has Metrics Server or Prometheus, we’ll use it for the heatmap. The K8s “metrics.k8s.io” API can be accessed via `clientset.MetricsV1beta1().PodMetricses(...)` or raw REST calls (as shown in sample code)【37†L291-L299】. Alternatively we could query Prometheus. For simplicity, start with Metrics Server (retrieve pod/node CPU/Memory) and render a small inline sparkline or bar chart in the pod list or a dedicated pane.  

【31†embed_image】 *Example TUI layout using tview’s grid: a header and footer span all columns, with a menu on the left and main content on the right【51†L81-L89】. Kubeflare will use similar pane splits (context list, details, etc.) with smooth navigation and focus changes.* 

## UI/UX Design & Banner  
- **Banner:**  On startup, display a stylized ASCII logo (“KUBEEFLARE”) with a purple gradient. We can generate this using a figlet-style font and apply color via Lip Gloss or an ASCII-logo library【46†L324-L332】. For example, the [cli-ascii-logo] tool shows how to apply “sunset” or custom palettes to text【46†L324-L332】. We will define a custom palette from deep purple (e.g. `#4B0082`) to lighter purple (e.g. `#9370DB`), so the logo looks premium. The rest of the UI will echo this theme.  
- **Layout:**  Use a multi-pane layout. For example: **Top bar** for current context/namespace display and help; **Left pane** for menus (Contexts, Namespaces, Pods, Services, Tools, Settings, etc.); **Main area** for details (resource list or YAML, logs, etc.); **Bottom bar** for status messages or a command prompt. We’ll ensure components resize smoothly on terminal resize. In Bubble Tea, we can use its viewport or Grid model, or in tview use `Grid` containers. Animations (like sliding between views) can be achieved by updating the model with timed transitions – Bubble Tea’s update loop supports smooth animations if we control the frame rate. Subtle transitions (fading or moving panels) will give a modern feel.  
- **Color & Style:**  Every text/color choice must support “deep purple to light purple”. For example, use a dark purple background for headers (RGB ~ 72,49,144), and lavender/light-purple accents for highlights and selected items. Borders and lines can be a medium purple. Error messages or “grep highlights” in logs could be bright orange/red to stand out against purple. LipsGloss allows gradient backgrounds for text boxes, and blinking or progress indicators can have subtle animations (e.g. a pulsing spinner). Key hints (e.g. `[ENTER] select, [q] quit`) should be drawn in a contrasting color.  
- **Interactions:**  We’ll adopt common patterns: arrow or `j/k` keys to navigate lists, `/` to focus a search filter, Enter to drill down, and easily dismiss views with `Esc` or `q`. For “search logs” we’ll highlight matches in real time (e.g. errors in red). Buttons or list selections will have hover/focus effects. Context switches or screen changes should not feel jarring; we might use a brief fade (in text TUIs, often simply clearing and redrawing is enough, but we can implement a quick “wipe” or appear animation if feasible). The CLI should feel “snappy” – any loading (e.g. fetching pods) should show a spinner or loading indicator rather than blocking.  
- **Responsiveness:** The layout must handle small terminals (mobile developers) vs large monitors. On small widths, the menu pane could collapse to a single-column header; on large screens, multiple columns can appear (e.g. Pod list and Pod detail side-by-side). Tview’s responsive layout example【51†L81-L89】 shows how to add alternate layouts for narrow vs wide terminals; we’ll adopt a similar approach.  

## Feature Implementation & Tasks  
Below is a breakdown of each feature with implementation steps and priority:

- **1. Switch Context:** *(High Priority)*  
  - UI: “Contexts” list panel (with search). When user selects, call `clientcmd.NewNonInteractiveDeferredLoadingClientConfig(…, ConfigOverrides{CurrentContext: newContext}).ClientConfig()` to load the chosen context【48†L218-L226】. Update the app’s `KUBECONFIG` pointer (or write to kubeconfig if making permanent).  
  - Handle cases: if cluster unreachable, show error. Update all other views to reflect new cluster.  
  - **Tradeoff:** Changing context resets the entire view; ensure any pending operations (like logs) stop/refresh.  

- **2. Switch Namespace:** *(High Priority)*  
  - UI: “Namespaces” list (under current context). On selection, either override the current context’s namespace via clientcmd, or use `kubectl config set-context --current --namespace=<ns>`. (Programmatically, set `ContextOverrides{Namespace: newNS}` with clientcmd). Refresh resource views to that namespace.  
  - Provide a “view: all namespaces” toggle for multi-namespace features.  

- **3. Add Context:** *(Medium)*  
  - UI: form to enter new context parameters (cluster name, server URL, credentials or choose existing user entry).  
  - Implementation: Use client-go’s `ClientConfigLoadingRules` or exec `kubectl config set-cluster/user/context` under the hood to append a new context.  
  - This is essentially editing `~/.kube/config`. We must validate input. Perhaps reuse [cli-runtime](https://github.com/kubernetes/cli-runtime) helpers if needed.  

- **4. Create/Update Secret:** *(Medium)*  
  - UI: form prompting key-value pairs (with toggles for type: Opaque, TLS, docker-registry, etc). The user can add multiple keys.  
  - Implementation: On submit, construct a `v1.Secret{}` (populating `Data` or `StringData`) and call `client.CoreV1().Secrets(ns).Create(...)` or `.Update(...)` as appropriate【34†L132-L140】【34†L144-L146】. Handle base64 encoding for binary data.  
  - Security: warn if editing an existing secret (confirmation). Ensure secrets are not accidentally printed in UI logs.  

- **5. Create/Update ConfigMap:** *(Medium)*  
  - UI: similar to Secret. Provide a YAML editor or key/value form.  
  - Implementation: Use `client.CoreV1().ConfigMaps(ns).Create/Update`【34†L132-L140】【34†L144-L146】. Leverage existing form code from secrets.  

- **6. Utility Tools (Debug Pods):** *(Medium)*  
  - UI: “Troubleshoot” menu listing tools (netshoot, dig/nslookup, curl, busybox, python, golang, trivy, etc.).  
  - Implementation: On select, launch a pod in the current namespace, using `client.CoreV1().Pods(ns).Create(...)` with the chosen image and `command: ["/bin/sh"]` (or entrypoint overrides). Attach stdin/stdout through `kubectl exec` or API (`client.CoreV1().RESTClient().Post().Resource("pods/exec")`). Consider using ephemeral containers if on new K8s (but we’ll just use pods for simplicity).  
  - Track these pods in a “Tool pods” view, allowing the user to delete them when done.  

- **7. Live Log Streaming (“Tail-and-Search”):** *(High)*  
  - UI: When the user selects a pod, split the pane to show each container’s live logs (multi-pane or tabbed). Provide a filter box; as the user types, highlight matching lines (errors in red/orange).  
  - Implementation: For each selected container, call `client.CoreV1().Pods(ns).GetLogs(pod, &PodLogOptions{Container: c.Name, Follow: true})` and stream continuously. Process lines and apply regex filters in real time. Use a text buffer that scrolls.  
  - **Performance:** Keep only the latest N lines in memory to avoid overflow. Pause streams if user scrolls history. Use channels to merge outputs.  
  - **Failure Modes:** Handle log stream disconnections (retry or exit).  

【4†embed_image】 *Streaming logs example: K9s’s multi-pane logs view【3†L27-L30】 (here filtered for errors in red). Kubeflare will support similar real-time log tailing with a live grep filter (highlighting critical lines) for multi-container pods.*  

- **8. Port-Forward Manager:** *(Medium)*  
  - UI: “Port Forwards” view listing all active forwards (local→pod:port). Each entry shows PID or ID, local port, target pod/container.  
  - Implementation: When user initiates a forward (via menu on a service/pod), run `kubectl port-forward` in a subprocess or use `client-go/tools/portforward`. Track the `StopChan`. Expose a key to kill an entry.  
  - The UI should update in real time when forwards are added/removed.  

- **9. RBAC “Can-I” Visualizer:** *(Medium)*  
  - UI: Let user pick a ServiceAccount, Role, or User and click “Show Permissions”. Display a matrix or table of verbs (get, list, create, delete, etc.) vs resources (pods, deployments, etc.), marking allowed vs denied.  
  - Implementation: Wrap `kubectl auth can-i --list --as <user/sa>` logic (via `client.AuthorizationV1().SelfSubjectAccessReview()` or simply exec). We can call the API for each (resource, verb) combination or use `SelfSubjectRulesReview` which lists all perms. Format results in a table (like k9s RBAC view【3†L43-L48】).  
  - Security: This requires permission on the cluster; the current user must be allowed to query RBAC (likely yes if admin).  

- **10. Resource Usage Heatmap (Metrics):** *(Low/Optional)*  
  - UI: In the pod or node list view, show a small bar chart or sparkline of CPU/Memory usage next to each entry (e.g. 10-character sparkline). Colors (green→red) indicate usage percent.  
  - Implementation: Periodically fetch metrics from the Metrics API (e.g. `clientset.MetricsV1beta1().NodeMetricses().List(...)` and `.PodMetricses(namespace)`【37†L291-L299】). Compute usage%. Use a simple text-based chart component (Bubble Tea has [bubbles/charts] or we can print Unicode bars). If Metrics Server is absent, show “N/A” or disable this feature.  
  - **Failure Mode:** Metrics queries may timeout; handle gracefully (skip update).  

- **11. Multi-Namespace Watch Mode:** *(Low)*  
  - UI: “Watch” screen where user selects several namespaces (up to 3-4). Split the main pane into columns, each streaming a resource list or event log for one namespace.  
  - Implementation: Use `SharedInformerFactory` or simply issue concurrent `List/Watches` on pods across namespaces. Update each column’s list live. This is essentially like running multiple `kubectl get pods -w -n X` in one UI.  
  - **Tradeoff:** More namespaces = more API calls. We should limit to a few (configurable). If too many, throttle updates or warn the user.  

## Testing, CI/CD, Documentation  
- **Testing:**  Write unit tests for business logic using *fake clients*. Kubernetes client-go provides a `fake.NewSimpleClientset()`【56†L139-L148】 which simulates API resources. For example, tests can create a fake clientset, pre-populate it (`clientset.CoreV1().Namespaces().Create(...)`) and verify our code’s reactions【56†L139-L148】. This allows testing secret/config creation, context changes, etc., without a real cluster. For UI logic (Bubble Tea models), write table-driven tests on the model’s `Update` function. Additionally, create integration tests using [Kind](https://kind.sigs.k8s.io) or a local cluster to verify end-to-end (e.g. contexts listing, log tailing).  
- **CI/CD:**  Use GitHub Actions for automation. Typical workflow: on push, run `go fmt/vet/lint` and `go test ./...`. On push of a version tag, run [GoReleaser] to build and publish binaries (Linux/Mac/Windows). Example: use `actions/checkout` with `fetch-depth: 0`, `actions/setup-go`, then `goreleaser/goreleaser-action@v7` as shown in GoReleaser docs【40†L373-L382】. Include a step to run `goreleaser --snapshot --skip-publish` on PRs for validation. Publish a Homebrew or Scoop formula via goreleaser.  
- **Documentation:**  Write a comprehensive `README.md` with usage examples for every feature. Document prerequisites (kubectl config, Metrics Server). Provide a quickstart (install via krew or binary), and config file spec if any. Include screenshots or ASCII art examples of the UI. Also generate `--help` text via Cobra for each command. Maintain a `CHANGELOG.md` for releases. Encourage contributions with a CONTRIBUTING guide.  

**Sources:** We’ve based this plan on patterns from tools like k9s and Kubetui【12†L146-L154】【14†L374-L382】, standard Go libraries (Cobra, client-go)【44†L108-L116】【48†L218-L226】, and examples of implementing features (e.g. live log tailing and metrics retrieval【3†L27-L30】【37†L291-L299】). Each component should be built with best practices (error handling, auth scope, concurrent updates) in mind, and prioritized for reliability and usability.  

