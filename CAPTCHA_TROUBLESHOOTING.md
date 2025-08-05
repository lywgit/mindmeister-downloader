# MindMeister Downloader - Troubleshooting CAPTCHA Issues

## The Human Verification Problem

MindMeister (and many websites) use CAPTCHA and bot detection to prevent automated access. When you see "verify that you are a human user", this is expected behavior.

## Recommended Approach

### Option 1: Manual Login First (Recommended)
1. Set `HEADLESS=false` in your `.env` file
2. Run the program and manually complete the login process:
   - Solve any CAPTCHAs
   - Complete Google 2FA if enabled
   - Wait for successful login to MindMeister dashboard
3. The program will continue automatically after login

### Option 2: Use Existing Browser Session
1. Open your regular browser (Chrome/Safari/Firefox)
2. Log into MindMeister manually
3. Keep that session open
4. Use cookie extraction method (requires additional implementation)

### Option 3: API Access (Future Enhancement)
- Check if MindMeister offers official API access
- This would be the most reliable long-term solution

## Current Program Behavior

When the program detects verification challenges, it will:
1. ⚠️  Display a warning about human verification
2. Wait up to 2 minutes for CAPTCHA completion
3. Continue with login process
4. Wait up to 5 minutes for manual completion

## Tips to Avoid Detection

1. **Use non-headless mode**: Set `HEADLESS=false`
2. **Add delays**: The program already includes reasonable delays
3. **Use during off-peak hours**: Less likely to trigger aggressive bot detection
4. **Don't run frequently**: Space out your download sessions

## If You Keep Getting Blocked

1. Try using a different IP address (VPN)
2. Clear browser cache and cookies
3. Wait 24 hours before trying again
4. Consider using MindMeister's official export features manually
