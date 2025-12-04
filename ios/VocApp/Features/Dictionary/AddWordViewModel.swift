import Foundation
import Combine

class AddWordViewModel: ObservableObject {
    @Published var japaneseWord: String = ""
    @Published var meaning: String = ""
    @Published var partOfSpeech: String = ""
    @Published var memo: String = ""
    @Published var isLoading: Bool = false
    @Published var errorMessage: String? = nil
    @Published var wordAddedSuccessfully: Bool = false

    private var apiService: APIService
    private var cancellables = Set<AnyCancellable>()

    init(apiService: APIService = .shared) {
        self.apiService = apiService
    }

    func addWord() {
        isLoading = true
        errorMessage = nil
        wordAddedSuccessfully = false

        let newWord = DictionaryEntry(
            userId: "tempUser", // Placeholder, will be dynamic
            japaneseWord: japaneseWord,
            meaning: meaning,
            partOfSpeech: partOfSpeech.isEmpty ? nil : partOfSpeech,
            memo: memo.isEmpty ? nil : memo,
            creationDate: Date(),
            lastModifiedDate: Date()
        )

        apiService.request(endpoint: "/words", method: "POST", body: newWord) { [weak self] (result: Result<DictionaryEntry, APIError>) in
            DispatchQueue.main.async {
                self?.isLoading = false
                switch result {
                case .success(_):
                    self?.wordAddedSuccessfully = true
                    // Clear form fields on success
                    self?.japaneseWord = ""
                    self?.meaning = ""
                    self?.partOfSpeech = ""
                    self?.memo = ""
                case .failure(let error):
                    self?.errorMessage = error.localizedDescription
                }
            }
        }
    }
}
