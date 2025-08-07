How to use cookies with YouTube Download Bot
===========================================

If you're having issues downloading videos (age-restricted, private, or region-blocked content),
you can provide YouTube cookies to authenticate your requests.

## Getting cookies from your browser:

### Method 1: Browser Extension (Recommended)
1. Install "Get cookies.txt LOCALLY" extension for Chrome/Firefox
2. Go to youtube.com and log in to your account
3. Click the extension icon and export cookies
4. Save the file as "cookies.txt" in this directory

### Method 2: Manual Export (Advanced)
1. Open Developer Tools (F12) in your browser
2. Go to youtube.com and log in
3. Go to Application/Storage tab
4. Export cookies in Netscape format
5. Save as "cookies.txt" in this directory

## File placement:
Place your cookies.txt file in this directory:
/path/to/yt_dowloadbot/cookies/cookies.txt

## Environment setup:
Add this to your .env file:
COOKIE_FILE=/app/cookies/cookies.txt

## Docker usage:
The docker-compose.yml already mounts this directory.
Just place your cookies.txt file here and set COOKIE_FILE in .env

## Security Warning:
- Never share your cookies file with others
- Cookies contain authentication data for your account
- The cookies.txt file is gitignored for security
- Cookies expire and may need periodic refresh

## Troubleshooting:
- Make sure cookies.txt is in Netscape format
- Ensure file permissions allow reading
- Check that cookies aren't expired
- Try refreshing cookies if downloads fail

Example .env configuration:
TELEGRAM_BOT_TOKEN=your_bot_token_here
COOKIE_FILE=/app/cookies/cookies.txt
