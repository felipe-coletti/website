# Website

My personal website, blog and portfolio with a modern goth web design.

## Structure

The site is split by who can reach each part. The public front end (`client`) is served by a read-only server (`server`): it has no write routes, so the public site offers no way to change the content. Writing happens only in the admin (`admin`, served by `server/cmd/admin`), which runs on the author's machine. The client and the admin each have a README with their own decisions.

On the server, the handlers call the queries directly, with no service layer in between: the site only reads and shows content, so a layer would only forward calls. The models and images packages don't know the database; encoding and decoding stay with the code that reads and writes it.

## License

The code is licensed under the MIT License. This excludes the visual identity (styles, colors, themes, and icons) and the content (texts and posts).

The fonts, Cormorant Garamond and Raleway, are under the SIL Open Font License 1.1; each license is next to its font in `client/src/assets/fonts`. The site serves them itself, so that no visit is reported to a font service.
