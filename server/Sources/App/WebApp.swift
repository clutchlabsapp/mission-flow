import Foundation
import Vapor

/// Serves the built web app from the API process, so one server answers both
/// the browser and the integrations.
///
/// The alternative was a proxy in front holding a copy of the app's routing —
/// which paths are the API, which are hashed assets, which fall back to the
/// SPA. That is application knowledge, and kept in a proxy config it drifts
/// from the application. Here it lives once, next to the routes it describes,
/// and whatever sits in front needs to know nothing but where to forward.
struct WebAppMiddleware: AsyncMiddleware {
    /// Absolute path to the build output, with a trailing slash.
    let root: String

    /// Paths the server answers itself. Everything else is the single-page
    /// app's, including paths that match no file — that is what makes a deep
    /// link work on a refresh.
    ///
    /// This is the one thing a front-end proxy would otherwise have to be told,
    /// so it is stated once, here.
    static let reservedPrefixes = ["/api", "/health"]

    /// Built files live here under content-hashed names. A miss is a miss: the
    /// name identifies exact bytes, so if they are gone the request is asking
    /// for a build that no longer exists — usually a browser holding an old
    /// page open across a deploy. Answering it with the app's HTML would send
    /// back a document where a script was expected, and the browser reports
    /// that as a syntax error in a file it cannot show. A 404 says what
    /// actually happened.
    static let assetPrefix = "/assets/"

    init(root: String) {
        self.root = root.hasSuffix("/") ? root : root + "/"
    }

    func respond(to request: Request, chainingTo next: any AsyncResponder) async throws -> Response {
        guard request.method == .GET || request.method == .HEAD else {
            return try await next.respond(to: request)
        }
        let path = request.url.path
        guard !Self.reservedPrefixes.contains(where: { path == $0 || path.hasPrefix($0 + "/") }) else {
            return try await next.respond(to: request)
        }
        guard let resolved = resolve(path) else {
            return try await next.respond(to: request)
        }
        return try await serve(resolved, to: request)
    }

    // MARK: - Resolving

    private struct Resolved {
        let path: String
        /// The media type of the *original* file, which an encoded variant
        /// must still be served as.
        let mediaType: HTTPMediaType?
        let isHashed: Bool
    }

    /// Maps a URL path to a file, falling back to the app's entry point.
    ///
    /// Returns nil only when there is no entry point to fall back to, which
    /// means nothing was built — the request then continues to the router and
    /// comes back as an ordinary 404 rather than a confusing blank page.
    private func resolve(_ urlPath: String) -> Resolved? {
        let decodedPath = urlPath.removingPercentEncoding ?? urlPath
        if let decoded = urlPath.removingPercentEncoding,
           !decoded.contains(".."),
           let candidate = safePath(decoded),
           FileManager.default.fileExists(atPath: candidate),
           !isDirectory(candidate) {
            return Resolved(
                path: candidate,
                mediaType: mediaType(of: candidate),
                // Vite content-hashes everything under /assets, so those URLs
                // name one immutable byte sequence for ever.
                isHashed: decoded.hasPrefix("/assets/")
            )
        }

        // Never fall back for a build file: see `assetPrefix`.
        guard !decodedPath.hasPrefix(Self.assetPrefix) else { return nil }

        let index = root + "index.html"
        guard FileManager.default.fileExists(atPath: index) else { return nil }
        return Resolved(path: index, mediaType: .html, isHashed: false)
    }

    /// Joins the request path to the root and refuses anything that escapes it.
    ///
    /// The `..` check above catches the obvious form. This catches the rest by
    /// following symlinks on both sides before comparing: standardizing a path
    /// resolves `..` but not links, so a link inside the build pointing out of
    /// it would otherwise pass. Both sides are resolved, so a build directory
    /// that is itself reached through a link still matches.
    private func safePath(_ decoded: String) -> String? {
        let joined = root + decoded.drop(while: { $0 == "/" })
        let resolved = URL(fileURLWithPath: joined).resolvingSymlinksInPath().standardizedFileURL.path
        let resolvedRoot = URL(fileURLWithPath: root).resolvingSymlinksInPath().standardizedFileURL.path
        guard resolved == resolvedRoot || resolved.hasPrefix(resolvedRoot + "/") else {
            return nil
        }
        return resolved
    }

    private func isDirectory(_ path: String) -> Bool {
        var directory: ObjCBool = false
        _ = FileManager.default.fileExists(atPath: path, isDirectory: &directory)
        return directory.boolValue
    }

    private func mediaType(of path: String) -> HTTPMediaType? {
        let ext = URL(fileURLWithPath: path).pathExtension
        return ext.isEmpty ? nil : HTTPMediaType.fileExtension(ext)
    }

    // MARK: - Serving

    /// Pre-compressed variants, best first. The build writes these; nothing is
    /// compressed per request.
    private static let encodings = [(token: "br", suffix: ".br"), (token: "gzip", suffix: ".gz")]

    private func serve(_ file: Resolved, to request: Request) async throws -> Response {
        let accepted = acceptedEncodings(request)
        var path = file.path
        var encoding: String?
        for candidate in Self.encodings where accepted.contains(candidate.token) {
            let variant = file.path + candidate.suffix
            if FileManager.default.fileExists(atPath: variant) {
                path = variant
                encoding = candidate.token
                break
            }
        }

        // The media type is the original's: a browser asked for JavaScript and
        // must be told it got JavaScript, whatever it was encoded with. The
        // ETag comes from the bytes actually sent, so each encoding gets its
        // own and a cache cannot cross them.
        let response = try await request.fileio.asyncStreamFile(at: path, mediaType: file.mediaType)

        if let encoding {
            response.headers.replaceOrAdd(name: .contentEncoding, value: encoding)
        }
        // Always, even when this response is uncompressed: a shared cache that
        // stored it must not hand it to a client that would have been offered
        // brotli, or the reverse.
        response.headers.replaceOrAdd(name: .vary, value: "Accept-Encoding")
        response.headers.replaceOrAdd(
            name: .cacheControl,
            // A hashed name cannot change meaning, so it never needs
            // revalidating. Everything else — index.html above all — must be
            // rechecked, or a deploy never reaches anyone.
            value: file.isHashed ? "public, max-age=31536000, immutable" : "no-cache"
        )
        return response
    }

    /// The encodings the caller will accept, ignoring any explicitly refused
    /// with `q=0`.
    private func acceptedEncodings(_ request: Request) -> Set<String> {
        guard let header = request.headers.first(name: .acceptEncoding) else { return [] }
        var accepted: Set<String> = []
        for part in header.split(separator: ",") {
            let pieces = part.split(separator: ";")
            let token = pieces[0].trimmingCharacters(in: .whitespaces).lowercased()
            let refused = pieces.dropFirst().contains {
                $0.trimmingCharacters(in: .whitespaces).replacingOccurrences(of: " ", with: "") == "q=0"
            }
            if !refused { accepted.insert(token) }
        }
        return accepted
    }
}

extension Application {
    /// Installs web serving when a build has been pointed at, and says so.
    ///
    /// Unset means the API runs on its own, which is what the Vite dev server
    /// expects while someone is working on the front end.
    func serveWebApp(from path: String?) {
        guard let path, !path.isEmpty else {
            logger.info("WEB_ROOT is unset; serving the API only")
            return
        }
        guard FileManager.default.fileExists(atPath: path + "/index.html") else {
            // A file this user cannot reach looks the same as a missing one.
            logger.warning("WEB_ROOT '\(path)' has no index.html, or this user cannot read it; serving the API only")
            return
        }
        middleware.use(WebAppMiddleware(root: path))
        logger.info("serving the web app from \(path)")
    }
}
