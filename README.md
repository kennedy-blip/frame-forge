# FRAME-FORGE

Offline-first multitrack video editor and motion studio.

## Stack
Vue 3.5, pure ES2024 JavaScript, Vite, Capacitor 6, Rust and Go timeline parity cores. The web runtime does not require Rust or Go.

## Development
`npm ci` then `npm run dev`.

## Verification
`npm run audit:ts`, `npm run test:js`, `npm run test:go`, `npm run test:rust`, `npm run build`.

## Android
`npm run android:sync`, then `cd android && ./gradlew assembleRelease`.

Export availability is runtime-dependent. WebM is offered only when MediaRecorder and canvas capture are supported. Project JSON and PNG frame export remain available independently.
