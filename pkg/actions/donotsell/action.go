package donotsell

import (
	"github.com/Thomashighbaugh/banished/pkg/actions"
	"github.com/Thomashighbaugh/banished/pkg/config"
	"github.com/sirupsen/logrus"
)

type DoNotSellAction struct {
	*actions.CommonAction
}

func New(logger *logrus.Entry, configuration config.Interface) (DoNotSellAction, error) {
	return DoNotSellAction{
		CommonAction: &actions.CommonAction{
			Logger:        logger,
			Configuration: configuration,
			ActionType:    "donotsell",
		},
	}, nil
}
