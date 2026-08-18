// Package queue is who is waiting, where, and for how long. Its state lives in Redis because it is measured in seconds, not in rows.
//
// The four folders every CSMix slice grows - api, app, domain, infra - appear
// here when there is something to put in them, and not before.
package queue
