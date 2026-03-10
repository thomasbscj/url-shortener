# URL SHORTENER - ENCURTADOR DE URL
- By/por: Thomás Braga.
## Index - Índice

- [Project/Projeto](#1---the-project--o-projeto)
- [API](#2---the-api--a-api)
- [Features/Características](#3---features--características)
- [Licence/Licença](#4---licence--licença)

## 1 - The project / O Projeto
### EN
- This project is a URL Shortener that intends to be a high performance and robust backend using Go and its cuncurrency and binary object features. 
- This is NOT an attempt to recreate an entire production ready system. This is why there is no user, tenant, authentication, rate limiting, etc. The focus is on the shortener implementation.
### PT
- Esse projeto é o backend de um encurtador de URL que tem como objetivo ser performático e robusto. Isso será alcançado pelo grande uso de concorrência e notação binária de objetos.
- Isso NÃO é uma tentativa de recriar um sistema pronto para produção. Por isso, não há usuários, tenants, autenticação, rate-limiting, etc. O foco é na implementação do encurtador.


## 2 - The API / A API
### EN
The API has two endpoints: ```POST /url``` to create a shot URL and ```GET /{url}``` to be redirected to the target URL.
### PT
A API possui dois endpoints: ```POST /url``` para criar uma URL encurtada, e ```GET /{url}``` para ser redirecionado ao alvo da URL.


## 3 - Features / Características
### EN
- Extremely fast hashsing with xxHash (less than 100ns per hash) and 18.446.744.073.709.551.616 possible* URLs.
- Caching with Redis with invalidation (less than 1ms latency per request).
- Use of PostgreSQL to ensure reliability and performance even in cache misses.
- ```*This is clearly a lot more than necessary. However, custom length output hash algorithms usually have more overhead.``` 
### PT
- Hashing extremamente rápido com xxHash (menos de 100ns por hash) e 18.446.744.073.709.551.616 URLs possíveis*.
- Cache com Redis usando invalidação (menos de 1ms por chamada).
- Uso de PostgreSQL para garantir consistência e performance mesmo em cache misses.
- ```*Isso é evidentemente muito mais do que o necessário. Contudo, algorítmos de hash de tamanho de output variado costumam ter mais overhead.``` 


## 4 - Licence / Licença
- MIT
