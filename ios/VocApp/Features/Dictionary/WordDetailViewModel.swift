import Foundation
import Combine

class WordDetailViewModel: ObservableObject {
    @Published var isLoading: Bool = false
    @Published var errorMessage: String? = nil
    @Published var wordDeletedSuccessfully: Bool = false

    private var apiService: APIService
    private var cancellables = Set<AnyCancellable>()

    init(apiService: APIService = .shared) {
        self.apiService = apiService
    }

    func deleteWord(id: String) {
        isLoading = true
        errorMessage = nil
        wordDeletedSuccessfully = false

        apiService.deleteWord(id: id) { [weak self] result in
            DispatchQueue.main.async {
                self?.isLoading = false
                switch result {
                case .success:
                    self?.wordDeletedSuccessfully = true
                case .failure(let error):
                    self?.errorMessage = error.localizedDescription
                }
            }
        }
    }
}
