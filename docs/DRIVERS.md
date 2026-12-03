# Driver management

Driver priority is an existing suitable Windows driver, a Windows-supported mechanism, then an approved official manufacturer source. The project ships no driver collection and performs no automatic download.

Catalog records include hardware IDs, manufacturer/model, HTTPS source, SHA-256, expected publisher, and architecture. Matching is classified as EXACT_MATCH, COMPATIBLE_MATCH, MANUFACTURER_ONLY, or UNKNOWN. Downloads are explicit, streamed to a restrictive temporary file, limited in size, restricted to HTTPS (including redirects), and retained only after SHA-256 matches. Installation is a separate action after verification. The helper currently supports verified `.inf` packages only; full Authenticode publisher/certificate-chain verification is remaining work.

