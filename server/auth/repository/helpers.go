package repository

import "go.mongodb.org/mongo-driver/v2/bson"

// scoped excludes soft-deleted documents from an audited resource's filter.
func scoped(filter bson.M) bson.M {
	filter["deleted_at"] = bson.M{"$exists": false}
	return filter
}
