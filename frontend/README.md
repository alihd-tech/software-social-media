# React Native application

`npm install && npm start` starts Expo. The frontend uses Expo Router and a shared native/web design system.

- Sign-up and sign-in are connected to the Go API.
- Session tokens are stored using SecureStore on native and memory on web.
- Users can create software and organization identities, edit authorized profiles and switch active identities.
- Set EXPO_PUBLIC_API_URL in a local frontend/.env for physical devices; host API on an accessible interface for testing and configure CORS for browser origins.
- iOS/Android bundle identifiers are provisional and must be replaced before store distribution.
- Current design intentionally focuses on onboarding and identity workspace, not a mock feed.
