
data class Student(val name: String, val percentage: Double)

private const val PASS_MARK = 40.0

fun Student.hasPassed(): Boolean = percentage >= PASS_MARK

fun main() {
    val cohort = listOf(
        Student("Karan", 91.0),
        Student("Neha", 38.5),
        Student("Vikram", 74.0),
        Student("Pooja", 52.5)
    )

    val passedStudentNames = cohort
        .filter { student -> student.hasPassed() }
        .map { student -> student.name }
    println("Passed students: $passedStudentNames")

    val rankedNames = cohort
        .sortedByDescending { it.percentage }
        .map { it.name }
    println("Names sorted by percentage (desc): $rankedNames")

    val classAverage = cohort
        .map { it.percentage }
        .average()
    println("Average percentage: $classAverage")

    val statusSummary = cohort
        .groupBy { if (it.hasPassed()) "Pass" else "Fail" }
        .mapValues { entry -> entry.value.count() }
    println("Counts by group: $statusSummary")
}
