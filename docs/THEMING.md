# Theming

The design source of truth is `design-system/pos-device-bridge/MASTER.md`. Brand colors are centralized in `ui/theme/tokens.go`: primary `#098B21`, deep `#036D17`, mid `#0D8D25`, and bright `#34B84C`.

System is the default. Light is white + green. Dark is black + green. The choice is atomically persisted in the user configuration directory. A supplied official logo was not present during bootstrap, so no replacement was invented; add the official asset as `assets/logo.svg` when available.

