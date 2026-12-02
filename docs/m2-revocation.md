# M2 revocation semantics

HTTP requests revalidate the original access credential at principal resolution and after waiting for the workspace execution lock. Workspace grants are rechecked after waiting. Expired, rotated or revoked access credentials fail the recheck. Refresh does not transfer an in-flight request to a new credential.

Revocation is an admission control, not a guarantee of cancellation of already admitted operations. Trusted processes may continue until completion or timeout. External filesystem changes and the interval between authorization and process launch remain race windows. Live acceptance and CI are required.
