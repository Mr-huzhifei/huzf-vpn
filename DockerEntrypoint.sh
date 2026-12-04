#!/bin/sh

# Start fail2ban
[ "${XUI_ENABLE_FAIL2BAN:-false}" = "true" ] && fail2ban-client -x start

# Run huzf
exec /app/huzf
