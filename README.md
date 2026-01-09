# etchteeteepee : HTTP Server

## Preface

This is a project done using the course by Primagen titled `From TCP to HTTP`

### RFCS

-   [RFC 9110 HTTP Semantics](https://www.rfc-editor.org/rfc/rfc9110.html)
-   [RFC 9112 HTTP 1.1](https://www.rfc-editor.org/rfc/rfc9112.html)

### HTTP Message

#### According to the RFC 9112

```
HTTP-message   = start-line CRLF
                  *( field-line CRLF )
                  CRLF
                  [ message-body ]

  start-line     = request-line / status-line
    request-line   = method SP request-target SP HTTP-version
      method         = token

      request-target = origin-form
                      / absolute-form
                      / authority-form
                      / asterisk-form
        origin-form    = absolute-path [ "?" query ]
        absolute-form  = absolute-URI
        authority-form = uri-host ":" port
        asterisk-form  = "*"


      HTTP-version   = HTTP-name "/" DIGIT "." DIGIT
        HTTP-name      = %s"HTTP"


    status-line = HTTP-version SP status-code SP [ reason-phrase ]
        HTTP-version   = HTTP-name "/" DIGIT "." DIGIT
          HTTP-name      = %s"HTTP"

        status-code    = 3DIGIT

        reason-phrase  = 1*( HTAB / SP / VCHAR / obs-text )

  field-line   = field-name ":" OWS field-value OWS

  message-body = *OCTET
```

Examples:

Origin Form

```
GET /where?q=now HTTP/1.1
Host: www.example.org
```

Absolute Form

```
GET http://www.example.org/pub/WWW/TheProject.html HTTP/1.1
```

Authority Form

```
CONNECT www.example.com:80 HTTP/1.1
Host: www.example.com
```

Asterisk Form

```
OPTIONS * HTTP/1.1
```

#### Simplified Form

```
<METHOD> /<RESOURCE-PATH> HTTP/<PROTOCOL-VERSION>\r\n
<FIELD>: <VALUE>\r\n
...
\r\n
<BODY>
```
