import Foundation
import Combine

class DictionaryListViewModel: ObservableObject {
    @Published var dictionaryEntries: [DictionaryEntry] = []
    @Published var isLoading: Bool = false
    @Published var errorMessage: String? = nil
    @Published var searchText: String = "" {
        didSet {
            if searchText.isEmpty {
                fetchWords() // If search text is empty, show all words
            } else {
                searchWords()
            }
        }
    }

    private var apiService: APIService
    private var cancellables = Set<AnyCancellable>()

    init(apiService: APIService = .shared) {
        self.apiService = apiService
        self.dictionaryEntries = apiService.loadDictionaryEntriesFromCache() // Load from cache on init
    }

    func fetchWords() {
        isLoading = true
        errorMessage = nil

        apiService.fetchWords { [weak self] (result: Result<[DictionaryEntry], APIError>) in
            DispatchQueue.main.async {
                self?.isLoading = false
                switch result {
                case .success(let entries):
                    self?.dictionaryEntries = entries
                    self?.apiService.saveDictionaryEntriesToCache(entries) // Save to cache after successful fetch
                case .failure(let error):
                    self?.errorMessage = error.localizedDescription
                    // If API fails, ensure we still show cached data if available
                    if self?.dictionaryEntries.isEmpty ?? true {
                         self?.dictionaryEntries = self?.apiService.loadDictionaryEntriesFromCache() ?? []
                    }
                }
            }
        }
    }

    func searchWords() {
        isLoading = true
        errorMessage = nil

        if searchText.isEmpty {
            fetchWords() // If search text is empty, show all words (fetched or cached)
            return
        }

        apiService.searchWords(query: searchText) { [weak self] (result: Result<[DictionaryEntry], APIError>) in
            DispatchQueue.main.async {
                self?.isLoading = false
                switch result {
                case .success(let entries):
                    self?.dictionaryEntries = entries
                    // Decisions about caching search results can be more complex,
                    // for now, we only cache the full list of words.
                case .failure(let error):
                    self?.errorMessage = error.localizedDescription
                }
            }
        }
    }
}
