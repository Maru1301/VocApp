import Foundation

struct DictionaryEntry: Codable, Identifiable {
    var id: String?
    let userId: String
    let japaneseWord: String
    let meaning: String
    let partOfSpeech: String?
    let memo: String?
    let creationDate: Date
    let lastModifiedDate: Date

    enum CodingKeys: String, CodingKey {
        case id = "id"
        case userId
        case japaneseWord
        case meaning
        case partOfSpeech
        case memo
        case creationDate
        case lastModifiedDate
    }
}
