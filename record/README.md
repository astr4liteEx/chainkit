# Records

`record` extracts the JSON Lines reader, member editor, emitter and problem
type from report's Go SDK for use by all tools. `Records` yields original lines
and continues after malformed or oversized lines. Filters pass unknown kinds
and upstream problems through from `Rec.Raw` unchanged. Use `Rec.Decode` with
the versions that a reader actually understands; a missing version means 1.

`Observation`, `Host`, `Service` and `Component` are the shared entity kinds,
matching the schemas in `../schema/`. They keep unknown members in `Extra`;
optional members whose zero value is meaningful, such as `cvss.score` and
`component.confidence`, are pointers so re-emitting a decoded record does not
drop them. Typed decoding does not enforce every schema rule: callers check
required members and the kind's semantic constraints themselves.

`Emit` sets the shared type's kind and current schema version, and performs
one write per complete line. It does not validate every schema constraint;
the caller must supply the required members. A sink or renderer must read the
entire input and pass on all problems before deciding whether it can act.
