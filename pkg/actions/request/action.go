package request

import (
	"github.com/Thomashighbaugh/banished/pkg/actions"
	"github.com/Thomashighbaugh/banished/pkg/config"
	"github.com/sirupsen/logrus"
)

type RequestAction struct {
	*actions.CommonAction
}

func New(logger *logrus.Entry, configuration config.Interface) (RequestAction, error) {
	return RequestAction{
		CommonAction: &actions.CommonAction{
			Logger:        logger,
			Configuration: configuration,
			ActionType:    "request",
		},
	}, nil
}
