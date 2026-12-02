UPDATE oauth_sessions SET session_id=lower(hex(randomblob(32))) WHERE session_id='';
