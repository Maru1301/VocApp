import Foundation

// Assuming DataModels.swift defines DictionaryEntry and it's in the same module
// If not, you might need an explicit import for a framework or target.
// For now, we assume it's implicitly available or in the same module source files.


enum APIError: Error {
    case invalidURL
    case noData
    case decodingError(Error)
    case networkError(Error)
    case serverError(statusCode: Int, message: String?)
    case unknownError
}

class APIService {
    static let shared = APIService() // Singleton

    private let baseURL: URL
    private let cachedEntriesKey = "cachedDictionaryEntries" // User defaults key

    init() {
        guard let url = URL(string: "http://localhost:8080/api/v1") else {
            fatalError("Invalid API Base URL")
        }
        self.baseURL = url
    }

    func request<T: Codable>(endpoint: String, method: String, body: T? = nil, completion: @escaping (Result<T, APIError>) -> Void) {
        guard let url = URL(string: "\(baseURL.absoluteString)\(endpoint)") else {
            completion(.failure(.invalidURL))
            return
        }

        var request = URLRequest(url: url)
        request.httpMethod = method
        request.addValue("application/json", forHTTPHeaderField: "Content-Type")

        if let body = body {
            do {
                request.httpBody = try JSONEncoder().encode(body)
            } catch {
                completion(.failure(.decodingError(error)))
                return
            }
        }

        URLSession.shared.dataTask(with: request) { data, response, error in
            if let error = error {
                completion(.failure(.networkError(error)))
                return
            }

            guard let httpResponse = response as? HTTPURLResponse else {
                completion(.failure(.unknownError))
                return
            }

            guard (200...299).contains(httpResponse.statusCode) else {
                let errorMessage = data.flatMap { String(data: $0, encoding: .utf8) }
                completion(.failure(.serverError(statusCode: httpResponse.statusCode, message: errorMessage)))
                return
            }

            guard let data = data else {
                completion(.failure(.noData))
                return
            }

            do {
                let decodedObject = try JSONDecoder().decode(T.self, from: data)
                completion(.success(decodedObject))
            } catch {
                completion(.failure(.decodingError(error)))
            }
        }.resume()
    }

    func addWord(word: DictionaryEntry, completion: @escaping (Result<DictionaryEntry, APIError>) -> Void) {
        request(endpoint: "/words", method: "POST", body: word, completion: completion)
    }

    func fetchWords(completion: @escaping (Result<[DictionaryEntry], APIError>) -> Void) {
        request(endpoint: "/words", method: "GET", completion: completion)
    }

    func searchWords(query: String, completion: @escaping (Result<[DictionaryEntry], APIError>) -> Void) {
        let encodedQuery = query.addingPercentEncoding(withAllowedCharacters: .urlQueryAllowed) ?? ""
        request(endpoint: "/search/words?q=\(encodedQuery)", method: "GET", completion: completion)
    }

    func deleteWord(id: String, completion: @escaping (Result<Void, APIError>) -> Void) {
        request(endpoint: "/words/\(id)", method: "DELETE") { (result: Result<Data, APIError>) in
            switch result {
            case .success(_):
                completion(.success(()))
            case .failure(let error):
                completion(.failure(error))
            }
        }
    }

    // MARK: - Caching
    func saveDictionaryEntriesToCache(_ entries: [DictionaryEntry]) {
        if let encoded = try? JSONEncoder().encode(entries) {
            UserDefaults.standard.set(encoded, forKey: cachedEntriesKey)
        }
    }

    func loadDictionaryEntriesFromCache() -> [DictionaryEntry] {
        if let savedEntries = UserDefaults.standard.data(forKey: cachedEntriesKey),
           let decodedEntries = try? JSONDecoder().decode([DictionaryEntry].self, from: savedEntries) {
            return decodedEntries
        }
        return []
    }
}
