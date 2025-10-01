package main

const emailHTML = `
<html>
  <body style="font-family: Arial, sans-serif; background:#fafbfc; margin:0; padding:30px;">
    <div style="max-width:480px; margin:auto; background:#fff; border-radius:8px; box-shadow:0 3px 12px #eee; padding:32px 24px;">
      <h2 style="color:#2552d0; margin-top:0;">New Contact Form Submission</h2>
      <table style="width:100%%; margin:16px 0 24px 0; border-collapse:collapse;">
        <tr>
          <td style="font-weight:600; padding:8px 0; width:100px;">Name:</td>
          <td style="padding:8px 0;">%s</td>
        </tr>
        <tr>
          <td style="font-weight:600; padding:8px 0;">Email:</td>
          <td style="padding:8px 0;">%s</td>
        </tr>
        <tr>
          <td style="font-weight:600; padding:8px 0; vertical-align:top;">Message:</td>
          <td style="padding:8px 0; white-space:pre-wrap;">%s</td>
        </tr>
      </table>
      <div style="color:#9da3ae; font-size:13px; border-top:1px solid #ededed; padding-top:24px; margin-top:24px;">
        <em>This message was sent from your website contact form.</em>
      </div>
    </div>
  </body>
</html>
`