# R170 F07 frozen candidate independent review

Risk: R2
Worker: Assigned R170 invite and password IMPLEMENTATION_WORKER
Reviewer: Sol 6.2 High independent R2 REVIEWER distinct from the implementation worker
Disposition: Accepted for exact separately released offline compile and one owned native invite/password campaign. Native evidence remains pending.

Reviewed exact ACTIVE `3d669780b60781b748d8446aede8825346cf5b58d5d5051219e0d2429e952393` and source release `2823eef5ef7905a7649c1ed9cda217489cebdc1b`. All 304 current backend Go/module inputs match worker freeze manifest `6af87ff8132c06b46cf6dea99accfa9ff39634f0bd29ab94336a62090e1dd341`. Its delta from the post-R172 303-input baseline is exactly the four seed-authorized paths. The API fixture raw SHA-256 is `5bc6863d7ed13204a8e45076f4a5dbbeaa14cdeebfc2c970ad984a190598d912`. Go formatting and code whitespace checks passed.

Source review verified the shared 72-byte validation and full bcrypt call, unchanged credential comparison for existing accounts, request-context invite target lookup and writes in a single transaction, fixed responses after failure, native duplicate classification at each insert, and success built from the saved membership only after commit. Existing user hash, identity and unrelated membership stay outside invitation writes. Existing role and tenant middleware, handler route, source paths and preexisting password checks remain intact.

The frozen fixture uses the actual mounted routes against owned MySQL 8.0.46, tests native constraints and collation, observes each actual duplicate in a bounded synthetic race, and verifies one durable winner and untouched retry. Scoped read/write callback faults preserve actual database postconditions. The known-abort case verifies both real inserts before rolling back the owned native transaction and observes the bounded failure. It leaves uncertain network commit acknowledgment outside the result. The fixture checks full 72-byte handling and no writes for rejected 73-byte requests, response and storage permissions through mounted Login and access routes, and both authorized and denied tenant paths. Final foreign-tenant assertions count writes and stored membership at the selected tenant. Verified exact declaration of the twenty invite cases and six named witnesses. No reviewer compile, application, provider, database or fixture effect took place.
